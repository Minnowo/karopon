package postgres

import (
	"context"
	"io"
	"karopon/src/database"

	"github.com/vinovest/sqlx"
)

func (db *PGDatabase) AddUserFood(ctx context.Context, food *database.TblUserFood) (int, error) {

	query := `
        INSERT INTO PON.USER_FOOD (USER_ID, NAME, UNIT, NOTE, PORTION, PROTEIN, CARB, FIBRE, FAT)
		VALUES (:user_id, :name, :unit, :note, :portion, :protein, :carb, :fibre, :fat)
        RETURNING ID;
    `

	id, err := db.NamedInsertReturningID(ctx, query, food)

	return id, alreadyExists(err)
}

func (db *PGDatabase) AddUserFoods(ctx context.Context, foods []database.TblUserFood) error {

	return db.WithTx(ctx, func(tx *sqlx.Tx) error {

		query := `
			INSERT INTO PON.USER_FOOD (USER_ID, NAME, UNIT, NOTE, PORTION, PROTEIN, CARB, FIBRE, FAT)
			VALUES (:user_id, :name, :unit, :note, :portion, :protein, :carb, :fibre, :fat)
    	`
		for _, food := range foods {

			_, err := tx.NamedExec(query, food)

			if err != nil {
				return err
			}
		}

		return nil
	})
}

func (db *PGDatabase) UpdateUserFood(
	ctx context.Context,
	rewriteFoodlogHistory bool,
	food *database.TblUserFood,
) error {

	err := db.WithTx(ctx, func(tx *sqlx.Tx) error {

		query := `UPDATE PON.USER_FOOD` +
			` SET` +
			` NAME    = :name,` +
			` UNIT    = :unit,` +
			` NOTE    = :note,` +
			` PORTION = :portion,` +
			` PROTEIN = :protein,` +
			` CARB    = :carb,` +
			` FIBRE   = :fibre,` +
			` FAT     = :fat` +
			` WHERE USER_ID = :user_id AND ID = :id`

		if _, err := tx.NamedExecContext(ctx, query, food); err != nil {
			return err
		}

		if !rewriteFoodlogHistory {
			return nil
		}

		// The macros of one unit; a copy, so the given food is not edited.
		perUnit := *food
		perUnit.Scale()

		// Only meals logged in the food's unit take its name and macros: those in an old unit
		// were a different food, and their portion cannot be converted.
		query = `UPDATE PON.USER_FOODLOG` +
			` SET` +
			` NAME    = $1,` +
			` PROTEIN = PORTION * $2,` +
			` CARB    = PORTION * $3,` +
			` FIBRE   = PORTION * $4,` +
			` FAT     = PORTION * $5` +
			` WHERE USER_ID = $6 AND FOOD_ID = $7 AND UNIT = $8`

		_, err := tx.ExecContext(
			ctx, query,
			food.Name, perUnit.Protein, perUnit.Carb, perUnit.Fibre, perUnit.Fat,
			food.UserID, food.ID, food.Unit,
		)
		if err != nil {
			return err
		}

		// An event log's net carbs is the sum of CARB - FIBRE over its food logs.
		query = `UPDATE PON.USER_EVENTLOG` +
			` SET NET_CARBS = (` +
			`  SELECT COALESCE(SUM(f.CARB - f.FIBRE), 0) FROM PON.USER_FOODLOG f` +
			`  WHERE f.EVENTLOG_ID = PON.USER_EVENTLOG.ID AND f.USER_ID = PON.USER_EVENTLOG.USER_ID` +
			` )` +
			` WHERE USER_ID = $1 AND ID IN (` +
			`  SELECT EVENTLOG_ID FROM PON.USER_FOODLOG WHERE USER_ID = $1 AND FOOD_ID = $2 AND UNIT = $3` +
			` )`

		_, err = tx.ExecContext(ctx, query, food.UserID, food.ID, food.Unit)

		return err
	})

	return alreadyExists(err)
}

func (db *PGDatabase) DeleteUserFood(ctx context.Context, userID int, foodID int) error {

	query := `
	DELETE FROM PON.USER_FOOD f
	WHERE f.USER_ID = $1 AND f.ID = $2
	`

	_, err := db.ExecContext(ctx, query, userID, foodID)

	return err
}

func (db *PGDatabase) LoadUserFoods(ctx context.Context, userID int, out *[]database.TblUserFood) error {
	query := `
		SELECT * FROM PON.USER_FOOD f
		WHERE f.USER_ID = $1
		ORDER BY f.NAME ASC
	`

	return db.SelectContext(ctx, out, query, userID)
}

func (db *PGDatabase) ExportUserFoodsCSV(ctx context.Context, w io.Writer) error {
	query := `SELECT * FROM PON.USER_FOOD`

	return db.ExportQueryRowsAsCsv(ctx, query, w)
}
