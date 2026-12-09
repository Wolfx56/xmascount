package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Wolfx56/xmascount/internal/auth"
	"github.com/Wolfx56/xmascount/internal/domain"
	"github.com/Wolfx56/xmascount/internal/store"
)

type expenseRequest struct {
	Title               string            `json:"title"`
	AmountCents         int64             `json:"amountCents"`
	PayerID             int64             `json:"payerId"`
	SpentOn             string            `json:"spentOn"`
	Notes               string            `json:"notes"`
	Category            string            `json:"category"`
	RecipientMemberID   *int64            `json:"recipientMemberId"`
	RecipientName       string            `json:"recipientName"`
	URL                 string            `json:"url"`
	HiddenFromMemberIDs []int64           `json:"hiddenFromMemberIds"`
	Split               domain.SplitInput `json:"split"`
}

type inputError struct {
	code    string
	message string
}

func (e *inputError) Error() string { return e.message }

func invalidInput(code, format string, args ...any) error {
	return &inputError{code: code, message: fmt.Sprintf(format, args...)}
}

func listExpenses(st *store.Store, kind, responseKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		filter := store.ExpenseFilter{Kind: kind}
		if kind == domain.KindExtra {
			filter.Category = strings.TrimSpace(c.Query("category"))
		} else {
			filter.ViewerID = auth.UserFrom(c).MemberID
		}
		expenses, err := st.ListExpenses(c.Request.Context(), filter)
		if err != nil {
			writeStoreError(c, err, "listing expenses", nil)
			return
		}
		c.JSON(http.StatusOK, gin.H{responseKey: expenses})
	}
}

func createExpense(st *store.Store, logger *slog.Logger, kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req expenseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		expense, err := prepareExpense(c.Request.Context(), st, kind, req, auth.UserFrom(c).MemberID)
		if err != nil {
			writeExpenseError(c, err, "creating expense", logger)
			return
		}
		created, err := st.CreateExpense(c.Request.Context(), expense)
		if err != nil {
			writeExpenseError(c, err, "creating expense", logger)
			return
		}
		c.JSON(http.StatusCreated, created)
	}
}

func updateExpense(st *store.Store, logger *slog.Logger, kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := expenseID(c)
		if !ok {
			return
		}
		existing, err := st.GetExpense(c.Request.Context(), id)
		if err != nil {
			writeStoreError(c, err, "loading expense", logger)
			return
		}
		user := auth.UserFrom(c)
		if existing.Kind != kind || existing.HiddenFrom(user.MemberID) {
			fail(c, http.StatusNotFound, "not_found", "Dépense introuvable.")
			return
		}

		var req expenseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		expense, err := prepareExpense(c.Request.Context(), st, kind, req, user.MemberID)
		if err != nil {
			writeExpenseError(c, err, "updating expense", logger)
			return
		}
		updated, err := st.UpdateExpense(c.Request.Context(), id, expense)
		if err != nil {
			writeExpenseError(c, err, "updating expense", logger)
			return
		}
		c.JSON(http.StatusOK, updated)
	}
}

func deleteExpense(st *store.Store, logger *slog.Logger, kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := expenseID(c)
		if !ok {
			return
		}
		existing, err := st.GetExpense(c.Request.Context(), id)
		if err != nil {
			writeStoreError(c, err, "loading expense", logger)
			return
		}
		if existing.Kind != kind || existing.HiddenFrom(auth.UserFrom(c).MemberID) {
			fail(c, http.StatusNotFound, "not_found", "Dépense introuvable.")
			return
		}
		if err := st.DeleteExpense(c.Request.Context(), id); err != nil {
			writeStoreError(c, err, "deleting expense", logger)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func prepareExpense(ctx context.Context, st *store.Store, kind string, req expenseRequest, viewerID int64) (domain.Expense, error) {
	members, err := st.ListMembers(ctx, true)
	if err != nil {
		return domain.Expense{}, err
	}
	memberByID := make(map[int64]domain.Member, len(members))
	for _, member := range members {
		memberByID[member.ID] = member
	}
	if _, ok := memberByID[req.PayerID]; !ok {
		return domain.Expense{}, invalidInput("member_not_found", "Le payeur sélectionné est introuvable.")
	}

	expense := domain.Expense{
		Kind:        kind,
		Title:       strings.TrimSpace(req.Title),
		AmountCents: req.AmountCents,
		PayerID:     req.PayerID,
		SpentOn:     strings.TrimSpace(req.SpentOn),
		Notes:       strings.TrimSpace(req.Notes),
		Shares:      nil,
	}
	if expense.SpentOn == "" {
		expense.SpentOn = time.Now().Format("2006-01-02")
	}

	switch kind {
	case domain.KindGift:
		expense.URL = strings.TrimSpace(req.URL)
		expense.RecipientName = strings.TrimSpace(req.RecipientName)
		if req.RecipientMemberID != nil && *req.RecipientMemberID > 0 {
			if expense.RecipientName != "" {
				return domain.Expense{}, invalidInput("invalid_recipient", "Choisissez un membre ou un destinataire libre, pas les deux.")
			}
			recipientID := *req.RecipientMemberID
			if _, ok := memberByID[recipientID]; !ok {
				return domain.Expense{}, invalidInput("member_not_found", "Le destinataire sélectionné est introuvable.")
			}
			expense.RecipientMemberID = &recipientID
		}
	case domain.KindExtra:
		expense.Category = strings.TrimSpace(req.Category)
		if expense.Category == "" {
			expense.Category = domain.CategoryOther
		}
	default:
		return domain.Expense{}, invalidInput("invalid_kind", "Type de dépense invalide.")
	}

	shares, err := domain.ResolveSplit(expense.AmountCents, req.Split, expense.PayerID)
	if err != nil {
		return domain.Expense{}, invalidInput("invalid_split", "%s", err.Error())
	}
	for _, share := range shares {
		if _, ok := memberByID[share.MemberID]; !ok {
			return domain.Expense{}, invalidInput("member_not_found", "Un participant sélectionné est introuvable.")
		}
	}
	expense.Shares = shares

	hidden := uniquePositiveIDs(req.HiddenFromMemberIDs)
	if len(hidden) > 0 && kind != domain.KindGift {
		return domain.Expense{}, invalidInput("invalid_visibility", "La visibilité ne s'applique qu'aux cadeaux.")
	}
	if kind == domain.KindGift && len(hidden) > 0 {
		involved := make(map[int64]bool, len(shares)+1)
		involved[expense.PayerID] = true
		for _, share := range shares {
			involved[share.MemberID] = true
		}
		for _, memberID := range hidden {
			if _, ok := memberByID[memberID]; !ok {
				return domain.Expense{}, invalidInput("member_not_found", "Une personne masquée est introuvable.")
			}
			if viewerID > 0 && memberID == viewerID {
				return domain.Expense{}, invalidInput("invalid_visibility", "Vous ne pouvez pas masquer un cadeau à vous-même.")
			}
			if involved[memberID] {
				return domain.Expense{}, invalidInput("invalid_visibility", "Le payeur et les participants voient toujours le cadeau.")
			}
		}
		expense.HiddenFromIDs = hidden
	}

	if err := domain.ValidateExpense(expense); err != nil {
		return domain.Expense{}, invalidInput("invalid_expense", "%s", err.Error())
	}
	return expense, nil
}

func uniquePositiveIDs(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	return unique
}

func expenseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(c, http.StatusBadRequest, "invalid_id", "Identifiant de dépense invalide.")
		return 0, false
	}
	return id, true
}

func writeExpenseError(c *gin.Context, err error, action string, logger *slog.Logger) {
	var input *inputError
	if errors.As(err, &input) {
		fail(c, http.StatusBadRequest, input.code, input.message)
		return
	}
	writeStoreError(c, err, action, logger)
}
