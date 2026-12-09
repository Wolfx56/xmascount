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
	item, err := st.CreateMealItem(ctx, dinner.ID, "Dinde", &member.ID, "Prévoir 4 kg")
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
