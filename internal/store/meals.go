package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Wolfx56/xmascount/internal/domain"
)

// ListMealDays returns the whole meal planning tree, ordered by position.
func (s *Store) ListMealDays(ctx context.Context) ([]domain.MealDay, error) {
	days, err := s.listMealDays(ctx)
	if err != nil {
		return nil, err
	}
	if len(days) == 0 {
		return days, nil
	}

	dayIndex := make(map[int64]int, len(days))
	for i := range days {
		dayIndex[days[i].ID] = i
		days[i].Meals = make([]domain.Meal, 0)
	}

	mealLocation := make(map[int64]struct {
		day  int
		meal int
	})
	mealRows, err := s.db.QueryContext(ctx, `
		SELECT id, day_id, label, COALESCE(time, ''), position
		FROM meals ORDER BY day_id, position, id`)
	if err != nil {
		return nil, err
	}
	for mealRows.Next() {
		var meal domain.Meal
		if err := mealRows.Scan(&meal.ID, &meal.DayID, &meal.Label, &meal.Time, &meal.Position); err != nil {
			_ = mealRows.Close()
			return nil, err
		}
		dayPos, ok := dayIndex[meal.DayID]
		if !ok {
			continue
		}
		meal.Items = make([]domain.MealItem, 0)
		days[dayPos].Meals = append(days[dayPos].Meals, meal)
		mealLocation[meal.ID] = struct {
			day  int
			meal int
		}{day: dayPos, meal: len(days[dayPos].Meals) - 1}
	}
	if err := mealRows.Err(); err != nil {
		_ = mealRows.Close()
		return nil, err
	}
	if err := mealRows.Close(); err != nil {
		return nil, err
	}

	itemRows, err := s.db.QueryContext(ctx, `
		SELECT id, meal_id, title, member_id, COALESCE(note, ''), amount_cents, done, position
		FROM meal_items ORDER BY meal_id, position, id`)
	if err != nil {
		return nil, err
	}
	for itemRows.Next() {
		var (
			item   domain.MealItem
			member sql.NullInt64
			done   int
		)
		if err := itemRows.Scan(&item.ID, &item.MealID, &item.Title, &member, &item.Note, &item.AmountCents, &done, &item.Position); err != nil {
			_ = itemRows.Close()
			return nil, err
		}
		item.Done = done == 1
		item.Shares = make([]domain.Share, 0)
		if member.Valid {
			id := member.Int64
			item.MemberID = &id
		}
		location, ok := mealLocation[item.MealID]
		if !ok {
			continue
		}
		days[location.day].Meals[location.meal].Items = append(days[location.day].Meals[location.meal].Items, item)
	}
	if err := itemRows.Err(); err != nil {
		_ = itemRows.Close()
		return nil, err
	}
	if err := itemRows.Close(); err != nil {
		return nil, err
	}

	shareRows, err := s.db.QueryContext(ctx, `
		SELECT meal_item_id, member_id, share_cents
		FROM meal_item_shares ORDER BY meal_item_id, member_id`)
	if err != nil {
		return nil, err
	}
	sharesByItem := make(map[int64][]domain.Share)
	for shareRows.Next() {
		var (
			itemID int64
			share  domain.Share
		)
		if err := shareRows.Scan(&itemID, &share.MemberID, &share.ShareCents); err != nil {
			_ = shareRows.Close()
			return nil, err
		}
		sharesByItem[itemID] = append(sharesByItem[itemID], share)
	}
	if err := shareRows.Err(); err != nil {
		_ = shareRows.Close()
		return nil, err
	}
	if err := shareRows.Close(); err != nil {
		return nil, err
	}
	for di := range days {
		for mi := range days[di].Meals {
			for ii := range days[di].Meals[mi].Items {
				itemID := days[di].Meals[mi].Items[ii].ID
				if shares, ok := sharesByItem[itemID]; ok {
					days[di].Meals[mi].Items[ii].Shares = shares
				}
			}
		}
	}
	return days, nil
}

func (s *Store) listMealDays(ctx context.Context) ([]domain.MealDay, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, COALESCE(date, ''), label, position
		FROM meal_days ORDER BY position, COALESCE(date, ''), id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	days := make([]domain.MealDay, 0)
	for rows.Next() {
		var day domain.MealDay
		if err := rows.Scan(&day.ID, &day.Date, &day.Label, &day.Position); err != nil {
			return nil, err
		}
		day.Meals = make([]domain.Meal, 0)
		days = append(days, day)
	}
	return days, rows.Err()
}

// GetMealDay loads a day without its children.
func (s *Store) GetMealDay(ctx context.Context, id int64) (domain.MealDay, error) {
	var day domain.MealDay
	err := s.db.QueryRowContext(ctx, `
		SELECT id, COALESCE(date, ''), label, position FROM meal_days WHERE id = ?`, id).
		Scan(&day.ID, &day.Date, &day.Label, &day.Position)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.MealDay{}, ErrNotFound
	}
	if err != nil {
		return domain.MealDay{}, err
	}
	day.Meals = make([]domain.Meal, 0)
	return day, nil
}

// GetMeal loads a meal without its items.
func (s *Store) GetMeal(ctx context.Context, id int64) (domain.Meal, error) {
	var meal domain.Meal
	err := s.db.QueryRowContext(ctx, `
		SELECT id, day_id, label, COALESCE(time, ''), position FROM meals WHERE id = ?`, id).
		Scan(&meal.ID, &meal.DayID, &meal.Label, &meal.Time, &meal.Position)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Meal{}, ErrNotFound
	}
	if err != nil {
		return domain.Meal{}, err
	}
	meal.Items = make([]domain.MealItem, 0)
	return meal, nil
}

// GetMealItem loads a single dish with its shares.
func (s *Store) GetMealItem(ctx context.Context, id int64) (domain.MealItem, error) {
	var (
		item   domain.MealItem
		member sql.NullInt64
		done   int
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT id, meal_id, title, member_id, COALESCE(note, ''), amount_cents, done, position
		FROM meal_items WHERE id = ?`, id).
		Scan(&item.ID, &item.MealID, &item.Title, &member, &item.Note, &item.AmountCents, &done, &item.Position)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.MealItem{}, ErrNotFound
	}
	if err != nil {
		return domain.MealItem{}, err
	}
	item.Done = done == 1
	if member.Valid {
		id := member.Int64
		item.MemberID = &id
	}
	shares, err := s.listMealItemShares(ctx, item.ID)
	if err != nil {
		return domain.MealItem{}, err
	}
	item.Shares = shares
	return item, nil
}

func (s *Store) listMealItemShares(ctx context.Context, itemID int64) ([]domain.Share, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT member_id, share_cents FROM meal_item_shares WHERE meal_item_id = ? ORDER BY member_id`, itemID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	shares := make([]domain.Share, 0)
	for rows.Next() {
		var share domain.Share
		if err := rows.Scan(&share.MemberID, &share.ShareCents); err != nil {
			return nil, err
		}
		shares = append(shares, share)
	}
	return shares, rows.Err()
}

// CreateMealDay appends a day at the end of the planning.
func (s *Store) CreateMealDay(ctx context.Context, date, label string) (domain.MealDay, error) {
	var position int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), -1) + 1 FROM meal_days`).Scan(&position); err != nil {
		return domain.MealDay{}, err
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO meal_days (date, label, position) VALUES (?, ?, ?)`,
		nullIfEmpty(date), label, position)
	if err != nil {
		return domain.MealDay{}, fmt.Errorf("insert meal day: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.MealDay{}, err
	}
	return s.GetMealDay(ctx, id)
}

// UpdateMealDay updates a day's label and date.
func (s *Store) UpdateMealDay(ctx context.Context, id int64, date, label string) (domain.MealDay, error) {
	res, err := s.db.ExecContext(ctx,
		`UPDATE meal_days SET date = ?, label = ? WHERE id = ?`, nullIfEmpty(date), label, id)
	if err != nil {
		return domain.MealDay{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return domain.MealDay{}, err
	}
	if affected == 0 {
		return domain.MealDay{}, ErrNotFound
	}
	return s.GetMealDay(ctx, id)
}

// DeleteMealDay removes a day; meals and items cascade.
func (s *Store) DeleteMealDay(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM meal_days WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateMeal appends a meal to a day.
func (s *Store) CreateMeal(ctx context.Context, dayID int64, label, mealTime string) (domain.Meal, error) {
	if _, err := s.GetMealDay(ctx, dayID); err != nil {
		return domain.Meal{}, err
	}
	var position int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) + 1 FROM meals WHERE day_id = ?`, dayID).Scan(&position); err != nil {
		return domain.Meal{}, err
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO meals (day_id, label, time, position) VALUES (?, ?, ?, ?)`,
		dayID, label, nullIfEmpty(mealTime), position)
	if err != nil {
		return domain.Meal{}, fmt.Errorf("insert meal: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Meal{}, err
	}
	return s.GetMeal(ctx, id)
}

// UpdateMeal updates a meal's label and time.
func (s *Store) UpdateMeal(ctx context.Context, id int64, label, mealTime string) (domain.Meal, error) {
	res, err := s.db.ExecContext(ctx,
		`UPDATE meals SET label = ?, time = ? WHERE id = ?`, label, nullIfEmpty(mealTime), id)
	if err != nil {
		return domain.Meal{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return domain.Meal{}, err
	}
	if affected == 0 {
		return domain.Meal{}, ErrNotFound
	}
	return s.GetMeal(ctx, id)
}

// DeleteMeal removes a meal; its items cascade.
func (s *Store) DeleteMeal(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM meals WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateMealItem appends a dish to a meal with its optional purchase shares.
func (s *Store) CreateMealItem(ctx context.Context, mealID int64, item domain.MealItem) (domain.MealItem, error) {
	if _, err := s.GetMeal(ctx, mealID); err != nil {
		return domain.MealItem{}, err
	}
	if item.Shares == nil {
		item.Shares = make([]domain.Share, 0)
	}
	if err := domain.ValidateMealItem(item); err != nil {
		return domain.MealItem{}, err
	}
	var position int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) + 1 FROM meal_items WHERE meal_id = ?`, mealID).Scan(&position); err != nil {
		return domain.MealItem{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.MealItem{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO meal_items (meal_id, title, member_id, note, amount_cents, done, position) VALUES (?, ?, ?, ?, ?, 0, ?)`,
		mealID, item.Title, nullInt64Ptr(item.MemberID), nullIfEmpty(item.Note), item.AmountCents, position)
	if err != nil {
		return domain.MealItem{}, fmt.Errorf("insert meal item: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.MealItem{}, err
	}
	if err := insertMealItemShares(ctx, tx, id, item.Shares); err != nil {
		return domain.MealItem{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.MealItem{}, err
	}
	return s.GetMealItem(ctx, id)
}

// UpdateMealItem replaces the editable fields, price and shares of a dish.
func (s *Store) UpdateMealItem(ctx context.Context, id int64, item domain.MealItem) (domain.MealItem, error) {
	if item.Shares == nil {
		item.Shares = make([]domain.Share, 0)
	}
	if err := domain.ValidateMealItem(item); err != nil {
		return domain.MealItem{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.MealItem{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		UPDATE meal_items SET title = ?, member_id = ?, note = ?, amount_cents = ?, done = ? WHERE id = ?`,
		item.Title, nullInt64Ptr(item.MemberID), nullIfEmpty(item.Note), item.AmountCents, boolInt(item.Done), id)
	if err != nil {
		return domain.MealItem{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return domain.MealItem{}, err
	}
	if affected == 0 {
		return domain.MealItem{}, ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM meal_item_shares WHERE meal_item_id = ?`, id); err != nil {
		return domain.MealItem{}, err
	}
	if err := insertMealItemShares(ctx, tx, id, item.Shares); err != nil {
		return domain.MealItem{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.MealItem{}, err
	}
	return s.GetMealItem(ctx, id)
}

func insertMealItemShares(ctx context.Context, tx *sql.Tx, itemID int64, shares []domain.Share) error {
	for _, share := range shares {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO meal_item_shares (meal_item_id, member_id, share_cents) VALUES (?, ?, ?)`,
			itemID, share.MemberID, share.ShareCents); err != nil {
			return fmt.Errorf("insert meal item share: %w", err)
		}
	}
	return nil
}

// DeleteMealItem removes a dish.
func (s *Store) DeleteMealItem(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM meal_items WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// MoveMealDay swaps a day with its neighbour.
func (s *Store) MoveMealDay(ctx context.Context, id int64, direction string) error {
	return s.moveMealEntity(ctx, "meal_days", "", 0, id, direction)
}

// MoveMeal swaps a meal with its neighbour inside the same day.
func (s *Store) MoveMeal(ctx context.Context, id int64, direction string) error {
	meal, err := s.GetMeal(ctx, id)
	if err != nil {
		return err
	}
	return s.moveMealEntity(ctx, "meals", "day_id", meal.DayID, id, direction)
}

// MoveMealItem swaps a dish with its neighbour inside the same meal.
func (s *Store) MoveMealItem(ctx context.Context, id int64, direction string) error {
	item, err := s.GetMealItem(ctx, id)
	if err != nil {
		return err
	}
	return s.moveMealEntity(ctx, "meal_items", "meal_id", item.MealID, id, direction)
}

func (s *Store) moveMealEntity(ctx context.Context, table, parentColumn string, parentID, id int64, direction string) error {
	if direction != "up" && direction != "down" {
		return fmt.Errorf("direction invalide")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	where := "1 = 1"
	args := make([]any, 0, 1)
	if parentColumn != "" {
		where = parentColumn + " = ?"
		args = append(args, parentID)
	}
	rows, err := tx.QueryContext(ctx,
		"SELECT id FROM "+table+" WHERE "+where+" ORDER BY position, id", args...) // #nosec G202 -- table and column come from internal constants only.
	if err != nil {
		return err
	}
	ids := make([]int64, 0)
	for rows.Next() {
		var rowID int64
		if err := rows.Scan(&rowID); err != nil {
			_ = rows.Close()
			return err
		}
		ids = append(ids, rowID)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	current := -1
	for i, rowID := range ids {
		if rowID == id {
			current = i
			break
		}
	}
	if current == -1 {
		return ErrNotFound
	}
	target := current - 1
	if direction == "down" {
		target = current + 1
	}
	if target < 0 || target >= len(ids) {
		return nil
	}

	if _, err := tx.ExecContext(ctx, "UPDATE "+table+" SET position = ? WHERE id = ?", target, ids[current]); err != nil { // #nosec G202 -- table comes from internal constants only.
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE "+table+" SET position = ? WHERE id = ?", current, ids[target]); err != nil { // #nosec G202 -- table comes from internal constants only.
		return err
	}
	return tx.Commit()
}
