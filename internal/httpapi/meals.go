package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Wolfx56/xmascount/internal/domain"
	"github.com/Wolfx56/xmascount/internal/store"
)

type mealDayRequest struct {
	Label string `json:"label"`
	Date  string `json:"date"`
}

type mealRequest struct {
	Label string `json:"label"`
	Time  string `json:"time"`
}

type mealItemRequest struct {
	Title       string            `json:"title"`
	MemberID    *int64            `json:"memberId"`
	Note        string            `json:"note"`
	Done        bool              `json:"done"`
	AmountCents int64             `json:"amountCents"`
	Split       domain.SplitInput `json:"split"`
}

type moveRequest struct {
	Direction string `json:"direction"`
}

func listMealDays(st *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		days, err := st.ListMealDays(c.Request.Context())
		if err != nil {
			writeStoreError(c, err, "listing meal days", nil)
			return
		}
		c.JSON(http.StatusOK, gin.H{"days": days})
	}
}

func createMealDay(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req mealDayRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		label, date, err := validateDayInput(req.Label, req.Date)
		if err != nil {
			writeExpenseError(c, err, "creating meal day", logger)
			return
		}
		day, err := st.CreateMealDay(c.Request.Context(), date, label)
		if err != nil {
			writeStoreError(c, err, "creating meal day", logger)
			return
		}
		c.JSON(http.StatusCreated, day)
	}
}

func updateMealDay(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := resourceID(c)
		if !ok {
			return
		}
		var req mealDayRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		label, date, err := validateDayInput(req.Label, req.Date)
		if err != nil {
			writeExpenseError(c, err, "updating meal day", logger)
			return
		}
		day, err := st.UpdateMealDay(c.Request.Context(), id, date, label)
		if err != nil {
			writeStoreError(c, err, "updating meal day", logger)
			return
		}
		c.JSON(http.StatusOK, day)
	}
}

func deleteMealDay(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := resourceID(c)
		if !ok {
			return
		}
		if err := st.DeleteMealDay(c.Request.Context(), id); err != nil {
			writeStoreError(c, err, "deleting meal day", logger)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func moveMealDay(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		moveMealEntity(c, logger, st.MoveMealDay)
	}
}

func createMeal(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		dayID, ok := resourceID(c)
		if !ok {
			return
		}
		var req mealRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		label, mealTime, err := validateMealInput(req.Label, req.Time)
		if err != nil {
			writeExpenseError(c, err, "creating meal", logger)
			return
		}
		meal, err := st.CreateMeal(c.Request.Context(), dayID, label, mealTime)
		if err != nil {
			writeStoreError(c, err, "creating meal", logger)
			return
		}
		c.JSON(http.StatusCreated, meal)
	}
}

func updateMeal(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := resourceID(c)
		if !ok {
			return
		}
		var req mealRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		label, mealTime, err := validateMealInput(req.Label, req.Time)
		if err != nil {
			writeExpenseError(c, err, "updating meal", logger)
			return
		}
		meal, err := st.UpdateMeal(c.Request.Context(), id, label, mealTime)
		if err != nil {
			writeStoreError(c, err, "updating meal", logger)
			return
		}
		c.JSON(http.StatusOK, meal)
	}
}

func deleteMeal(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := resourceID(c)
		if !ok {
			return
		}
		if err := st.DeleteMeal(c.Request.Context(), id); err != nil {
			writeStoreError(c, err, "deleting meal", logger)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func moveMeal(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		moveMealEntity(c, logger, st.MoveMeal)
	}
}

func createMealItem(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		mealID, ok := resourceID(c)
		if !ok {
			return
		}
		var req mealItemRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		item, err := prepareMealItem(c.Request.Context(), st, req)
		if err != nil {
			writeExpenseError(c, err, "creating meal item", logger)
			return
		}
		created, err := st.CreateMealItem(c.Request.Context(), mealID, item)
		if err != nil {
			writeStoreError(c, err, "creating meal item", logger)
			return
		}
		c.JSON(http.StatusCreated, created)
	}
}

func updateMealItem(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := resourceID(c)
		if !ok {
			return
		}
		current, err := st.GetMealItem(c.Request.Context(), id)
		if err != nil {
			writeStoreError(c, err, "loading meal item", logger)
			return
		}
		var req mealItemRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		prepared, err := prepareMealItem(c.Request.Context(), st, req)
		if err != nil {
			writeExpenseError(c, err, "updating meal item", logger)
			return
		}
		current.Title = prepared.Title
		current.MemberID = prepared.MemberID
		current.Note = prepared.Note
		current.Done = req.Done
		current.AmountCents = prepared.AmountCents
		current.Shares = prepared.Shares
		updated, err := st.UpdateMealItem(c.Request.Context(), id, current)
		if err != nil {
			writeStoreError(c, err, "updating meal item", logger)
			return
		}
		c.JSON(http.StatusOK, updated)
	}
}

func deleteMealItem(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := resourceID(c)
		if !ok {
			return
		}
		if err := st.DeleteMealItem(c.Request.Context(), id); err != nil {
			writeStoreError(c, err, "deleting meal item", logger)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func moveMealItem(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		moveMealEntity(c, logger, st.MoveMealItem)
	}
}

type moveFunc func(context.Context, int64, string) error

func moveMealEntity(c *gin.Context, logger *slog.Logger, move moveFunc) {
	id, ok := resourceID(c)
	if !ok {
		return
	}
	var req moveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
		return
	}
	if req.Direction != "up" && req.Direction != "down" {
		fail(c, http.StatusBadRequest, "invalid_direction", "Direction invalide.")
		return
	}
	if err := move(c.Request.Context(), id, req.Direction); err != nil {
		writeStoreError(c, err, "moving meal entity", logger)
		return
	}
	c.Status(http.StatusNoContent)
}

func validateDayInput(label, date string) (string, string, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		return "", "", invalidInput("invalid_label", "Le libellé du jour est obligatoire.")
	}
	if len([]rune(label)) > 120 {
		return "", "", invalidInput("invalid_label", "Le libellé du jour ne peut pas dépasser 120 caractères.")
	}
	date = strings.TrimSpace(date)
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return "", "", invalidInput("invalid_date", "Date invalide (format AAAA-MM-JJ attendu).")
		}
	}
	return label, date, nil
}

func validateMealInput(label, mealTime string) (string, string, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		return "", "", invalidInput("invalid_label", "Le libellé du repas est obligatoire.")
	}
	if len([]rune(label)) > 120 {
		return "", "", invalidInput("invalid_label", "Le libellé du repas ne peut pas dépasser 120 caractères.")
	}
	mealTime = strings.TrimSpace(mealTime)
	if mealTime != "" {
		if _, err := time.Parse("15:04", mealTime); err != nil {
			return "", "", invalidInput("invalid_time", "Heure invalide (format HH:MM attendu).")
		}
	}
	return label, mealTime, nil
}

func prepareMealItem(ctx context.Context, st *store.Store, req mealItemRequest) (domain.MealItem, error) {
	title, note, err := validateItemInput(req.Title, req.Note)
	if err != nil {
		return domain.MealItem{}, err
	}
	if err := validateMemberRef(ctx, st, req.MemberID); err != nil {
		return domain.MealItem{}, err
	}
	shares, err := domain.ResolveMealItemShares(req.AmountCents, req.Split, req.MemberID)
	if err != nil {
		return domain.MealItem{}, invalidInput("invalid_price", "%s", err.Error())
	}
	for _, share := range shares {
		if _, err := st.GetMember(ctx, share.MemberID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return domain.MealItem{}, invalidInput("member_not_found", "Un participant sélectionné est introuvable.")
			}
			return domain.MealItem{}, err
		}
	}
	return domain.MealItem{
		Title:       title,
		MemberID:    req.MemberID,
		Note:        note,
		AmountCents: req.AmountCents,
		Shares:      shares,
	}, nil
}

func validateItemInput(title, note string) (string, string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", "", invalidInput("invalid_title", "Le nom du plat est obligatoire.")
	}
	if len([]rune(title)) > 160 {
		return "", "", invalidInput("invalid_title", "Le nom du plat ne peut pas dépasser 160 caractères.")
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > 1000 {
		return "", "", invalidInput("invalid_note", "La note ne peut pas dépasser 1000 caractères.")
	}
	return title, note, nil
}

func validateMemberRef(ctx context.Context, st *store.Store, memberID *int64) error {
	if memberID == nil || *memberID <= 0 {
		return nil
	}
	if _, err := st.GetMember(ctx, *memberID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return invalidInput("member_not_found", "Le membre sélectionné est introuvable.")
		}
		return err
	}
	return nil
}

func resourceID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(c, http.StatusBadRequest, "invalid_id", "Identifiant invalide.")
		return 0, false
	}
	return id, true
}
