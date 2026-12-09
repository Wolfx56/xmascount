package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Wolfx56/xmascount/internal/auth"
	"github.com/Wolfx56/xmascount/internal/domain"
	"github.com/Wolfx56/xmascount/internal/store"
)

var colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type createMemberRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Color string `json:"color"`
	Role  string `json:"role"`
}

type updateMemberRequest struct {
	Name   *string `json:"name"`
	Email  *string `json:"email"`
	Color  *string `json:"color"`
	Role   *string `json:"role"`
	Active *bool   `json:"active"`
}

func meHandler(st *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := auth.UserFrom(c)
		member, err := st.GetMember(c.Request.Context(), user.MemberID)
		if err != nil {
			writeStoreError(c, err, "loading current member", nil)
			return
		}
		c.JSON(http.StatusOK, gin.H{"member": member, "isAdmin": member.IsAdmin()})
	}
}

func listMembers(st *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Every authenticated member can read the full family list (including
		// archived members) so old expenses can always resolve names and colors.
		// Only admins can mutate it.
		members, err := st.ListMembers(c.Request.Context(), true)
		if err != nil {
			writeStoreError(c, err, "listing members", nil)
			return
		}
		c.JSON(http.StatusOK, gin.H{"members": members})
	}
}

func createMember(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createMemberRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}
		name := strings.TrimSpace(req.Name)
		if err := validateName(name); err != nil {
			fail(c, http.StatusBadRequest, "invalid_name", err.Error())
			return
		}
		email := strings.TrimSpace(req.Email)
		if err := validateEmail(email); err != nil {
			fail(c, http.StatusBadRequest, "invalid_email", err.Error())
			return
		}
		role := req.Role
		if role == "" {
			role = domain.RoleMember
		}
		if err := validateRole(role); err != nil {
			fail(c, http.StatusBadRequest, "invalid_role", err.Error())
			return
		}
		color := req.Color
		if color == "" {
			color = domain.ColorForIndex(0)
		}
		if err := validateColor(color); err != nil {
			fail(c, http.StatusBadRequest, "invalid_color", err.Error())
			return
		}

		member, err := st.CreateMember(c.Request.Context(), domain.Member{
			Name: name, Email: email, Color: color, Role: role, Active: true,
		})
		if err != nil {
			writeStoreError(c, err, "creating member", logger)
			return
		}
		c.JSON(http.StatusCreated, member)
	}
}

func updateMember(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := memberID(c)
		if !ok {
			return
		}
		current, err := st.GetMember(c.Request.Context(), id)
		if err != nil {
			writeStoreError(c, err, "loading member", logger)
			return
		}

		var req updateMemberRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, "invalid_json", "Corps de requête invalide.")
			return
		}

		upd := store.MemberUpdate{}
		if req.Name != nil {
			name := strings.TrimSpace(*req.Name)
			if err := validateName(name); err != nil {
				fail(c, http.StatusBadRequest, "invalid_name", err.Error())
				return
			}
			upd.Name = &name
		}
		if req.Email != nil {
			email := strings.TrimSpace(*req.Email)
			if err := validateEmail(email); err != nil {
				fail(c, http.StatusBadRequest, "invalid_email", err.Error())
				return
			}
			upd.Email = &email
		}
		if req.Color != nil {
			if err := validateColor(*req.Color); err != nil {
				fail(c, http.StatusBadRequest, "invalid_color", err.Error())
				return
			}
			upd.Color = req.Color
		}
		if req.Role != nil {
			if err := validateRole(*req.Role); err != nil {
				fail(c, http.StatusBadRequest, "invalid_role", err.Error())
				return
			}
			upd.Role = req.Role
		}
		if req.Active != nil {
			upd.Active = req.Active
		}

		losesAdmin := current.Active && current.IsAdmin() &&
			((upd.Role != nil && *upd.Role != domain.RoleAdmin) || (upd.Active != nil && !*upd.Active))
		if losesAdmin {
			count, err := st.CountActiveAdmins(c.Request.Context())
			if err != nil {
				writeStoreError(c, err, "counting admins", logger)
				return
			}
			if count <= 1 {
				fail(c, http.StatusConflict, "last_admin", "Impossible de retirer le dernier administrateur actif.")
				return
			}
		}

		member, err := st.UpdateMember(c.Request.Context(), id, upd)
		if err != nil {
			writeStoreError(c, err, "updating member", logger)
			return
		}
		c.JSON(http.StatusOK, member)
	}
}

func archiveMember(st *store.Store, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := memberID(c)
		if !ok {
			return
		}
		current, err := st.GetMember(c.Request.Context(), id)
		if err != nil {
			writeStoreError(c, err, "loading member", logger)
			return
		}
		if !current.Active {
			c.JSON(http.StatusOK, current)
			return
		}
		if current.IsAdmin() {
			count, err := st.CountActiveAdmins(c.Request.Context())
			if err != nil {
				writeStoreError(c, err, "counting admins", logger)
				return
			}
			if count <= 1 {
				fail(c, http.StatusConflict, "last_admin", "Impossible d'archiver le dernier administrateur actif.")
				return
			}
		}
		active := false
		member, err := st.UpdateMember(c.Request.Context(), id, store.MemberUpdate{Active: &active})
		if err != nil {
			writeStoreError(c, err, "archiving member", logger)
			return
		}
		c.JSON(http.StatusOK, member)
	}
}

func memberID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(c, http.StatusBadRequest, "invalid_id", "Identifiant de membre invalide.")
		return 0, false
	}
	return id, true
}

func validateName(name string) error {
	if name == "" {
		return errors.New("Le nom est obligatoire")
	}
	if len([]rune(name)) > 80 {
		return errors.New("Le nom ne peut pas dépasser 80 caractères")
	}
	return nil
}

func validateEmail(email string) error {
	if email == "" {
		return nil
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return errors.New("Adresse email invalide")
	}
	return nil
}

func validateRole(role string) error {
	if role != domain.RoleAdmin && role != domain.RoleMember {
		return errors.New("Rôle invalide")
	}
	return nil
}

func validateColor(color string) error {
	if !colorPattern.MatchString(color) {
		return errors.New("Couleur invalide (format #RRGGBB attendu)")
	}
	return nil
}

func writeStoreError(c *gin.Context, err error, action string, logger *slog.Logger) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		fail(c, http.StatusNotFound, "not_found", "Ressource introuvable.")
	case errors.Is(err, store.ErrEmailExists):
		fail(c, http.StatusConflict, "email_exists", "Cet email est déjà utilisé par un autre membre.")
	case errors.Is(err, store.ErrLastAdmin):
		fail(c, http.StatusConflict, "last_admin", "Au moins un administrateur actif est requis.")
	case errors.Is(err, store.ErrInactive):
		fail(c, http.StatusForbidden, "inactive", "Ce membre est inactif.")
	case errors.Is(err, store.ErrInvalidShares):
		fail(c, http.StatusBadRequest, "invalid_split", "La répartition des parts est invalide.")
	default:
		if logger != nil {
			logger.Error(action, "error", err.Error())
		}
		fail(c, http.StatusInternalServerError, "internal", "Erreur interne.")
	}
}
