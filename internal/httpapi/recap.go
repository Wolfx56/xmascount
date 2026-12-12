package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Wolfx56/xmascount/internal/auth"
	"github.com/Wolfx56/xmascount/internal/domain"
	"github.com/Wolfx56/xmascount/internal/store"
)

type recapBalance struct {
	Member                  domain.Member `json:"member"`
	PaidCents               int64         `json:"paidCents"`
	OwedCents               int64         `json:"owedCents"`
	ReimbursedSentCents     int64         `json:"reimbursedSentCents"`
	ReimbursedReceivedCents int64         `json:"reimbursedReceivedCents"`
	BalanceCents            int64         `json:"balanceCents"`
}

type recapTotals struct {
	ExpensesCents int64 `json:"expensesCents"`
	GiftsCents    int64 `json:"giftsCents"`
	ExtrasCents   int64 `json:"extrasCents"`
	GiftCount     int   `json:"giftCount"`
	ExtraCount    int   `json:"extraCount"`
}

func recapHandler(st *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		viewerID := auth.UserFrom(c).MemberID
		members, err := st.ListMembers(ctx, true)
		if err != nil {
			writeStoreError(c, err, "loading recap members", nil)
			return
		}
		expenses, err := st.ListExpenses(ctx, store.ExpenseFilter{})
		if err != nil {
			writeStoreError(c, err, "loading recap expenses", nil)
			return
		}
		reimbursements, err := st.ListReimbursements(ctx)
		if err != nil {
			writeStoreError(c, err, "loading recap reimbursements", nil)
			return
		}

		balances, settlements := domain.ComputeRecap(members, expenses, reimbursements)
		visibleExpenses, hasHiddenGifts := visibleRecapExpenses(expenses, viewerID)
		memberByID := make(map[int64]domain.Member, len(members))
		for _, member := range members {
			memberByID[member.ID] = member
		}
		balanceDTOs := make([]recapBalance, 0, len(balances))
		for _, balance := range balances {
			member, ok := memberByID[balance.MemberID]
			if !ok {
				member = domain.Member{ID: balance.MemberID, Name: "Membre inconnu"}
			}
			balanceDTOs = append(balanceDTOs, recapBalance{
				Member:                  member,
				PaidCents:               balance.PaidCents,
				OwedCents:               balance.OwedCents,
				ReimbursedSentCents:     balance.ReimbursedSentCents,
				ReimbursedReceivedCents: balance.ReimbursedReceivedCents,
				BalanceCents:            balance.BalanceCents,
			})
		}

		totals := recapTotals{}
		for _, expense := range expenses {
			totals.ExpensesCents += expense.AmountCents
			if expense.Kind == domain.KindGift {
				totals.GiftsCents += expense.AmountCents
				totals.GiftCount++
			} else {
				totals.ExtrasCents += expense.AmountCents
				totals.ExtraCount++
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"members":        members,
			"balances":       balanceDTOs,
			"settlements":    settlements,
			"reimbursements": reimbursements,
			"expenses":       visibleExpenses,
			"totals":         totals,
			"hasHiddenGifts": hasHiddenGifts,
		})
	}
}

// visibleRecapExpenses hides gifts the viewer must not see, while keeping the
// global financial totals and balances intact.
func visibleRecapExpenses(expenses []domain.Expense, viewerID int64) ([]domain.Expense, bool) {
	visible := make([]domain.Expense, 0, len(expenses))
	hasHidden := false
	for _, expense := range expenses {
		if expense.Kind == domain.KindGift && expense.HiddenFrom(viewerID) {
			hasHidden = true
			continue
		}
		visible = append(visible, expense)
	}
	return visible, hasHidden
}
