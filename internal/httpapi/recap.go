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
	MealsCents    int64 `json:"mealsCents"`
	GiftCount     int   `json:"giftCount"`
	ExtraCount    int   `json:"extraCount"`
	MealCount     int   `json:"mealCount"`
}

type recapMeal struct {
	ID          int64          `json:"id"`
	DayID       int64          `json:"dayId"`
	DayLabel    string         `json:"dayLabel"`
	DayDate     string         `json:"dayDate,omitempty"`
	MealID      int64          `json:"mealId"`
	MealLabel   string         `json:"mealLabel"`
	Title       string         `json:"title"`
	MemberID    int64          `json:"memberId"`
	AmountCents int64          `json:"amountCents"`
	Shares      []domain.Share `json:"shares"`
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
		mealDays, err := st.ListMealDays(ctx)
		if err != nil {
			writeStoreError(c, err, "loading recap meals", nil)
			return
		}

		mealExpenses := domain.MealItemExpenses(mealDays)
		allExpenses := make([]domain.Expense, 0, len(expenses)+len(mealExpenses))
		allExpenses = append(allExpenses, expenses...)
		allExpenses = append(allExpenses, mealExpenses...)
		balances, settlements := domain.ComputeRecap(members, allExpenses, reimbursements)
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

		meals := make([]recapMeal, 0)
		for _, day := range mealDays {
			for _, meal := range day.Meals {
				for _, item := range meal.Items {
					if item.AmountCents <= 0 || item.MemberID == nil || *item.MemberID <= 0 {
						continue
					}
					shares := item.Shares
					if shares == nil {
						shares = make([]domain.Share, 0)
					}
					meals = append(meals, recapMeal{
						ID:          item.ID,
						DayID:       day.ID,
						DayLabel:    day.Label,
						DayDate:     day.Date,
						MealID:      meal.ID,
						MealLabel:   meal.Label,
						Title:       item.Title,
						MemberID:    *item.MemberID,
						AmountCents: item.AmountCents,
						Shares:      shares,
					})
					totals.ExpensesCents += item.AmountCents
					totals.MealsCents += item.AmountCents
					totals.MealCount++
				}
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"members":        members,
			"balances":       balanceDTOs,
			"settlements":    settlements,
			"reimbursements": reimbursements,
			"expenses":       visibleExpenses,
			"meals":          meals,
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
