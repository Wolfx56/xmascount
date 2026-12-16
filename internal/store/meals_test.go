package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Wolfx56/xmascount/internal/domain"
)

func TestMealPlanningTree(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "meals.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	member, err := st.CreateMember(ctx, domain.Member{Name: "Alice", Role: domain.RoleAdmin, Active: true})
	if err != nil {
		t.Fatal(err)
	}

	day1, err := st.CreateMealDay(ctx, "2026-12-24", "Mardi 24 décembre")
	if err != nil {
		t.Fatal(err)
	}
	day2, err := st.CreateMealDay(ctx, "2026-12-25", "Mercredi 25 décembre")
	if err != nil {
		t.Fatal(err)
	}
	if day1.Position >= day2.Position {
		t.Fatalf("day positions = %d, %d", day1.Position, day2.Position)
	}

	lunch, err := st.CreateMeal(ctx, day1.ID, "Déjeuner", "12:30")
	if err != nil {
		t.Fatal(err)
	}
	dinner, err := st.CreateMeal(ctx, day1.ID, "Dîner", "20:00")
	if err != nil {
		t.Fatal(err)
	}
	item, err := st.CreateMealItem(ctx, dinner.ID, domain.MealItem{
		Title:    "Dinde",
		MemberID: &member.ID,
		Note:     "Prévoir 4 kg",
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.MemberID == nil || *item.MemberID != member.ID {
		t.Fatalf("item = %+v", item)
	}

	days, err := st.ListMealDays(ctx)
	if err != nil || len(days) != 2 {
		t.Fatalf("ListMealDays = %+v, %v", days, err)
	}
	if len(days[0].Meals) != 2 || days[0].Meals[0].Label != "Déjeuner" || days[0].Meals[1].Label != "Dîner" {
		t.Fatalf("meals = %+v", days[0].Meals)
	}
	if len(days[0].Meals[1].Items) != 1 || days[0].Meals[1].Items[0].Title != "Dinde" {
		t.Fatalf("items = %+v", days[0].Meals[1].Items)
	}

	item.Done = true
	item.Note = "Prévoir 5 kg"
	updated, err := st.UpdateMealItem(ctx, item.ID, item)
	if err != nil || !updated.Done || updated.Note != "Prévoir 5 kg" {
		t.Fatalf("updated item = %+v, %v", updated, err)
	}

	if err := st.MoveMeal(ctx, dinner.ID, "up"); err != nil {
		t.Fatal(err)
	}
	days, err = st.ListMealDays(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if days[0].Meals[0].Label != "Dîner" || days[0].Meals[1].Label != "Déjeuner" {
		t.Fatalf("meals after move = %+v", days[0].Meals)
	}
	if err := st.MoveMeal(ctx, lunch.ID, "up"); err != nil {
		t.Fatal(err) // already first: no-op
	}

	if err := st.MoveMealDay(ctx, day2.ID, "up"); err != nil {
		t.Fatal(err)
	}
	days, err = st.ListMealDays(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if days[0].ID != day2.ID {
		t.Fatalf("days after move = %+v", days)
	}

	if err := st.DeleteMealDay(ctx, day1.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetMealItem(ctx, item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("item after cascade = %v, want ErrNotFound", err)
	}
	if _, err := st.GetMeal(ctx, dinner.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("meal after cascade = %v, want ErrNotFound", err)
	}
}

func TestMealItemPurchaseShares(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "meals.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	alice, err := st.CreateMember(ctx, domain.Member{Name: "Alice", Role: domain.RoleAdmin, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := st.CreateMember(ctx, domain.Member{Name: "Bob", Role: domain.RoleMember, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	day, err := st.CreateMealDay(ctx, "2026-12-24", "Mardi 24 décembre")
	if err != nil {
		t.Fatal(err)
	}
	meal, err := st.CreateMeal(ctx, day.ID, "Dîner", "20:00")
	if err != nil {
		t.Fatal(err)
	}

	item, err := st.CreateMealItem(ctx, meal.ID, domain.MealItem{
		Title:       "Dinde",
		MemberID:    &alice.ID,
		AmountCents: 1501,
		Shares: []domain.Share{
			{MemberID: alice.ID, ShareCents: 751},
			{MemberID: bob.ID, ShareCents: 750},
		},
	})
	if err != nil {
		t.Fatalf("CreateMealItem: %v", err)
	}
	if item.AmountCents != 1501 || len(item.Shares) != 2 ||
		item.Shares[0].MemberID != alice.ID || item.Shares[0].ShareCents != 751 ||
		item.Shares[1].MemberID != bob.ID || item.Shares[1].ShareCents != 750 {
		t.Fatalf("created item = %+v", item)
	}

	days, err := st.ListMealDays(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(days[0].Meals[0].Items) != 1 ||
		len(days[0].Meals[0].Items[0].Shares) != 2 ||
		days[0].Meals[0].Items[0].AmountCents != 1501 {
		t.Fatalf("listed item = %+v", days[0].Meals[0].Items)
	}

	item.AmountCents = 2000
	item.Shares = []domain.Share{
		{MemberID: alice.ID, ShareCents: 1000},
		{MemberID: bob.ID, ShareCents: 1000},
	}
	updated, err := st.UpdateMealItem(ctx, item.ID, item)
	if err != nil {
		t.Fatalf("UpdateMealItem: %v", err)
	}
	if updated.AmountCents != 2000 || len(updated.Shares) != 2 || updated.Shares[0].ShareCents != 1000 {
		t.Fatalf("updated item = %+v", updated)
	}

	updated.AmountCents = 0
	updated.Shares = []domain.Share{}
	cleared, err := st.UpdateMealItem(ctx, item.ID, updated)
	if err != nil {
		t.Fatalf("clearing price: %v", err)
	}
	if cleared.AmountCents != 0 || len(cleared.Shares) != 0 {
		t.Fatalf("cleared item = %+v", cleared)
	}

	updated.AmountCents = 500
	updated.Shares = []domain.Share{{MemberID: alice.ID, ShareCents: 500}}
	if _, err := st.UpdateMealItem(ctx, item.ID, updated); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteMealItem(ctx, item.ID); err != nil {
		t.Fatal(err)
	}
	var shareCount int
	if err := st.db.QueryRow(`SELECT COUNT(*) FROM meal_item_shares WHERE meal_item_id = ?`, item.ID).Scan(&shareCount); err != nil {
		t.Fatal(err)
	}
	if shareCount != 0 {
		t.Fatalf("shares after delete = %d, want 0", shareCount)
	}
}

func TestCreateMealRequiresDay(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "meals.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.CreateMeal(ctx, 999, "Dîner", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}
