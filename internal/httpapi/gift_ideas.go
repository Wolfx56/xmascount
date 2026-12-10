package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Wolfx56/xmascount/internal/auth"
	"github.com/Wolfx56/xmascount/internal/domain"
	"github.com/Wolfx56/xmascount/internal/store"
)

type giftIdeaRequest struct {
	Title              string  `json:"title"`
	URL                string  `json:"url"`
	Notes              string  `json:"notes"`
	RecipientMemberID  *int64  `json:"recipientMemberId"`
	RecipientMemberIDs []int64 `json:"recipientMemberIds"`
	RecipientName      string  `json:"recipientName"`
}

func listGiftIdeas(st *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		ideas, err := st.ListGiftIdeas(c.Request.Context(), auth.UserFrom(c).MemberID)
		if err != nil {
			writeStoreError(c, err, "listing gift ideas", nil)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ideas": ideas})
	}
}

func createGiftIdea(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req giftIdeaRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		idea, err := prepareGiftIdea(c.Request.Context(), st, req, auth.UserFrom(c).MemberID)
		if err != nil {
			writeGiftIdeaError(c, err, "creating gift idea", logger)
			return
		}
		created, err := st.CreateGiftIdea(c.Request.Context(), idea)
		if err != nil {
			writeGiftIdeaError(c, err, "creating gift idea", logger)
			return
		}
		c.JSON(http.StatusCreated, created)
	}
}

func updateGiftIdea(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := giftIdeaID(c)
		if !ok {
			return
		}
		existing, err := st.GetGiftIdea(c.Request.Context(), id)
		if err != nil {
			writeStoreError(c, err, "loading gift idea", logger)
			return
		}
		if existing.HiddenFrom(auth.UserFrom(c).MemberID) {
			fail(c, http.StatusNotFound, "not_found", "Idée cadeau introuvable.")
			return
		}

		var req giftIdeaRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		idea, err := prepareGiftIdea(c.Request.Context(), st, req, auth.UserFrom(c).MemberID)
		if err != nil {
			writeGiftIdeaError(c, err, "updating gift idea", logger)
			return
		}
		updated, err := st.UpdateGiftIdea(c.Request.Context(), id, idea)
		if err != nil {
			writeGiftIdeaError(c, err, "updating gift idea", logger)
			return
		}
		c.JSON(http.StatusOK, updated)
	}
}

func deleteGiftIdea(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := giftIdeaID(c)
		if !ok {
			return
		}
		existing, err := st.GetGiftIdea(c.Request.Context(), id)
		if err != nil {
			writeStoreError(c, err, "loading gift idea", logger)
			return
		}
		if existing.HiddenFrom(auth.UserFrom(c).MemberID) {
			fail(c, http.StatusNotFound, "not_found", "Idée cadeau introuvable.")
			return
		}
		if err := st.DeleteGiftIdea(c.Request.Context(), id); err != nil {
			writeStoreError(c, err, "deleting gift idea", logger)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func prepareGiftIdea(ctx context.Context, st *store.Store, req giftIdeaRequest, viewerID int64) (domain.GiftIdea, error) {
	members, err := st.ListMembers(ctx, true)
	if err != nil {
		return domain.GiftIdea{}, err
	}
	memberByID := make(map[int64]domain.Member, len(members))
	for _, member := range members {
		memberByID[member.ID] = member
	}

	idea := domain.GiftIdea{
		Title:             strings.TrimSpace(req.Title),
		URL:               strings.TrimSpace(req.URL),
		Notes:             strings.TrimSpace(req.Notes),
		RecipientName:     strings.TrimSpace(req.RecipientName),
		CreatedByMemberID: viewerID,
	}
	recipientIDs := req.RecipientMemberIDs
	if recipientIDs == nil && req.RecipientMemberID != nil && *req.RecipientMemberID > 0 {
		recipientIDs = []int64{*req.RecipientMemberID}
	}
	seen := make(map[int64]bool, len(recipientIDs))
	deduped := make([]int64, 0, len(recipientIDs))
	for _, recipientID := range recipientIDs {
		if recipientID <= 0 {
			return domain.GiftIdea{}, invalidInput("invalid_recipient", "Le destinataire sélectionné est introuvable.")
		}
		if _, ok := memberByID[recipientID]; !ok {
			return domain.GiftIdea{}, invalidInput("member_not_found", "Le destinataire sélectionné est introuvable.")
		}
		if seen[recipientID] {
			continue
		}
		seen[recipientID] = true
		deduped = append(deduped, recipientID)
	}
	idea.RecipientMemberIDs = deduped

	if err := domain.ValidateGiftIdea(idea); err != nil {
		return domain.GiftIdea{}, invalidInput("invalid_idea", "%s", err.Error())
	}
	return idea, nil
}

func giftIdeaID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(c, http.StatusBadRequest, "invalid_id", "Identifiant d'idée invalide.")
		return 0, false
	}
	return id, true
}

func writeGiftIdeaError(c *gin.Context, err error, action string, logger *slog.Logger) {
	var input *inputError
	if errors.As(err, &input) {
		fail(c, http.StatusBadRequest, input.code, input.message)
		return
	}
	writeStoreError(c, err, action, logger)
}
