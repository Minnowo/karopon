package sqlite

import (
	"context"
	"errors"
	"karopon/src/database"

	"github.com/vinovest/sqlx"
)

func (db *SqliteDatabase) AddUserPlan(ctx context.Context, p *database.TblUserPlan) (int, error) {

	var planID int

	err := db.WithTx(ctx, func(tx *sqlx.Tx) error {

		query := `
			INSERT INTO PON_USER_PLAN (USER_ID, NAME, NOTE, STRUCTURE, WEEK, SLOT)
			VALUES (:USER_ID, :NAME, :NOTE, :STRUCTURE, 1, 1)
		`

		id, err := db.NamedInsertGetLastRowIDTx(tx, query, p)

		planID = id

		return err
	})

	return planID, err
}

func (db *SqliteDatabase) UpdateUserPlan(ctx context.Context, p *database.TblUserPlan) error {

	structure, err := database.ParsePlanStructure(p.Structure)

	if err != nil {
		return err
	}

	return db.WithTx(ctx, func(tx *sqlx.Tx) error {

		current, err := db.loadPlanTx(tx, p.UserID, p.ID)

		if err != nil {
			return err
		}

		week, slot := database.ClampPlanPosition(structure.Weeks, len(structure.Slots), current.Week, current.Slot)

		query := `
			UPDATE PON_USER_PLAN
			SET NAME = $1, NOTE = $2, STRUCTURE = $3, WEEK = $4, SLOT = $5
			WHERE USER_ID = $6 AND ID = $7
		`

		_, err = tx.Exec(query, p.Name, p.Note, p.Structure, week, slot, p.UserID, p.ID)

		return err
	})
}

func (db *SqliteDatabase) SetUserPlanPosition(ctx context.Context, userID int, planID int, week int, slot int) error {

	return db.WithTx(ctx, func(tx *sqlx.Tx) error {

		current, err := db.loadPlanTx(tx, userID, planID)

		if err != nil {
			return err
		}

		structure, err := database.ParsePlanStructure(current.Structure)

		if err != nil {
			return err
		}

		week, slot = database.ClampPlanPosition(structure.Weeks, len(structure.Slots), week, slot)

		query := `UPDATE PON_USER_PLAN SET WEEK = $1, SLOT = $2 WHERE USER_ID = $3 AND ID = $4`

		_, err = tx.Exec(query, week, slot, userID, planID)

		return err
	})
}

func (db *SqliteDatabase) DeleteUserPlan(ctx context.Context, userID int, planID int) error {

	query := `DELETE FROM PON_USER_PLAN WHERE USER_ID = $1 AND ID = $2`

	_, err := db.ExecContext(ctx, query, userID, planID)

	return err
}

func (db *SqliteDatabase) LoadUserPlans(ctx context.Context, userID int, out *[]database.TblUserPlan) error {

	query := `
		SELECT ID, USER_ID, NAME, NOTE, STRUCTURE, WEEK, SLOT
		FROM PON_USER_PLAN
		WHERE USER_ID = $1
		ORDER BY NAME ASC, ID ASC
	`

	rows := []database.TblUserPlan{}

	if err := db.SelectContext(ctx, &rows, query, userID); err != nil {
		return err
	}

	*out = rows

	return nil
}

// advancePlanTx checks the plan of a new workout log and moves the plan on when the log was its
// next workout. A plan that is not the user's is cleared from the log, so the run isn't lost.
func (db *SqliteDatabase) advancePlanTx(tx *sqlx.Tx, wl *database.TblUserWorkoutLog) error {

	if wl.PlanID == nil {
		wl.PlanWeek = 0
		wl.PlanSlot = 0

		return nil
	}

	plan, err := db.loadPlanTx(tx, wl.UserID, *wl.PlanID)

	if errors.Is(err, database.ErrUserDoesNotHaveThisID) {
		wl.PlanID = nil
		wl.PlanWeek = 0
		wl.PlanSlot = 0

		return nil
	}

	if err != nil {
		return err
	}

	structure, err := database.ParsePlanStructure(plan.Structure)

	if err != nil {
		return err
	}

	week, slot := database.PlanPositionAfterLog(structure, plan.Week, plan.Slot, wl.PlanWeek, wl.PlanSlot)

	if week == plan.Week && slot == plan.Slot {
		return nil
	}

	query := `UPDATE PON_USER_PLAN SET WEEK = $1, SLOT = $2 WHERE USER_ID = $3 AND ID = $4`

	_, err = tx.Exec(query, week, slot, wl.UserID, *wl.PlanID)

	return err
}

// loadPlanTx loads one of the user's plans, or returns ErrUserDoesNotHaveThisID.
func (db *SqliteDatabase) loadPlanTx(tx *sqlx.Tx, userID int, planID int) (database.TblUserPlan, error) {

	var rows []database.TblUserPlan

	query := `SELECT ID, USER_ID, NAME, NOTE, STRUCTURE, WEEK, SLOT FROM PON_USER_PLAN WHERE USER_ID = $1 AND ID = $2`

	if err := tx.Select(&rows, query, userID, planID); err != nil {
		return database.TblUserPlan{}, err
	}

	if len(rows) == 0 {
		return database.TblUserPlan{}, database.ErrUserDoesNotHaveThisID
	}

	return rows[0], nil
}
