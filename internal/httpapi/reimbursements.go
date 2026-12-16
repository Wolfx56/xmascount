package httpapi

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/Wolfx56/xmascount/internal/auth"
	"github.com/Wolfx56/xmascount/internal/domain"
	"github.com/Wolfx56/xmascount/internal/store"
)

const maxReimbursementNoteLength = 500

type reimbursementRequest struct {
	FromMemberID int64  `json:"fromMemberId"`
	ToMemberID   int64  `json:"toMemberId"`
	AmountCents  int64  `json:"amountCents"`
	PaidOn       string `json:"paidOn"`
	Note         string `json:"note"`
}

func createReimbursement(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req reimbursementRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		if req.AmountCents <= 0 {
			fail(c, http.StatusBadRequest, "invalid_amount", "Le montant du remboursement doit être supérieur à zéro.")
			return
		}
		if req.FromMemberID <= 0 || req.ToMemberID <= 0 || req.FromMemberID == req.ToMemberID {
			fail(c, http.StatusBadRequest, "invalid_members", "Sélectionnez deux membres différents.")
			return
		}
		paidOn := strings.TrimSpace(req.PaidOn)
		if paidOn == "" {
			paidOn = time.Now().Format("2006-01-02")
		} else if _, err := time.Parse("2006-01-02", paidOn); err != nil {
			fail(c, http.StatusBadRequest, "invalid_date", "Date invalide (format AAAA-MM-JJ attendu).")
			return
		}
		note := strings.TrimSpace(req.Note)
		if utf8.RuneCountInString(note) > maxReimbursementNoteLength {
			fail(c, http.StatusBadRequest, "invalid_note", "La note ne peut pas dépasser 500 caractères.")
			return
		}

		ctx := c.Request.Context()
		members, err := st.ListMembers(ctx, true)
		if err != nil {
			writeStoreError(c, err, "loading reimbursement members", logger)
			return
		}
		fromKnown, toKnown := false, false
		for _, member := range members {
			if member.ID == req.FromMemberID {
				fromKnown = true
			}
			if member.ID == req.ToMemberID {
				toKnown = true
			}
		}
		if !fromKnown || !toKnown {
			fail(c, http.StatusBadRequest, "member_not_found", "Un membre sélectionné est introuvable.")
			return
		}
		expenses, err := st.ListExpenses(ctx, store.ExpenseFilter{})
		if err != nil {
			writeStoreError(c, err, "loading reimbursement expenses", logger)
			return
		}
		mealDays, err := st.ListMealDays(ctx)
		if err != nil {
			writeStoreError(c, err, "loading reimbursement meals", logger)
			return
		}
		expenses = append(expenses, domain.MealItemExpenses(mealDays)...)
		reimbursements, err := st.ListReimbursements(ctx)
		if err != nil {
			writeStoreError(c, err, "loading reimbursements", logger)
			return
		}
		balances, _ := domain.ComputeRecap(members, expenses, reimbursements)
		if !domain.CanReimburse(balances, req.FromMemberID, req.ToMemberID, req.AmountCents) {
			fail(c, http.StatusConflict, "stale_settlement",
				"Ce remboursement ne correspond plus aux soldes actuels. Rafraîchissez le récapitulatif.")
			return
		}

		created, err := st.CreateReimbursement(ctx, domain.Reimbursement{
			FromMemberID:      req.FromMemberID,
			ToMemberID:        req.ToMemberID,
			AmountCents:       req.AmountCents,
			PaidOn:            paidOn,
			Note:              note,
			CreatedByMemberID: auth.UserFrom(c).MemberID,
		})
		if err != nil {
			writeStoreError(c, err, "creating reimbursement", logger)
			return
		}
		c.JSON(http.StatusCreated, created)
	}
}

func deleteReimbursement(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			fail(c, http.StatusBadRequest, "invalid_id", "Identifiant de remboursement invalide.")
			return
		}
		if err := st.DeleteReimbursement(c.Request.Context(), id); err != nil {
			writeStoreError(c, err, "deleting reimbursement", logger)
			return
		}
		c.Status(http.StatusNoContent)
	}
}
