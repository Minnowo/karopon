package sqlite

import (
	"context"
	"karopon/src/database"

	"github.com/vinovest/sqlx"
)

func (db *SqliteDatabase) AddUserAccessToken(ctx context.Context, t *database.TblUserAccessToken) (int, error) {

	var tokenID int

	err := db.WithTx(ctx, func(tx *sqlx.Tx) error {

		query := `
			INSERT INTO PON_USER_ACCESS_TOKEN (USER_ID, NAME, TOKEN, SCOPES, EXPIRES, LAST_USED)
			VALUES (:USER_ID, :NAME, :TOKEN, :SCOPES, :EXPIRES, :LAST_USED)
		`

		id, err := db.NamedInsertGetLastRowIDTx(tx, query, t)

		tokenID = id

		return err
	})

	return tokenID, err
}

func (db *SqliteDatabase) LoadUserAccessTokens(
	ctx context.Context,
	userID int,
	out *[]database.TblUserAccessToken,
) error {

	query := `
		SELECT ID, USER_ID, CREATED, NAME, TOKEN, SCOPES, EXPIRES, LAST_USED
		FROM PON_USER_ACCESS_TOKEN
		WHERE USER_ID = $1
		ORDER BY ID DESC
	`

	rows := []database.TblUserAccessToken{}

	if err := db.SelectContext(ctx, &rows, query, userID); err != nil {
		return err
	}

	*out = rows

	return nil
}

func (db *SqliteDatabase) LoadUserAccessTokenByHash(
	ctx context.Context,
	hash []byte,
	out *database.TblUserAccessToken,
) error {

	query := `
		SELECT ID, USER_ID, CREATED, NAME, TOKEN, SCOPES, EXPIRES, LAST_USED
		FROM PON_USER_ACCESS_TOKEN
		WHERE TOKEN = $1
	`

	return db.GetContext(ctx, out, query, hash)
}

func (db *SqliteDatabase) SetUserAccessTokenLastUsed(ctx context.Context, id int, at database.TimeMillis) error {

	query := `UPDATE PON_USER_ACCESS_TOKEN SET LAST_USED = $1 WHERE ID = $2`

	_, err := db.ExecContext(ctx, query, at, id)

	return err
}

func (db *SqliteDatabase) UpdateUserAccessToken(ctx context.Context, t *database.TblUserAccessToken) error {

	query := `UPDATE PON_USER_ACCESS_TOKEN SET NAME = $1, SCOPES = $2, EXPIRES = $3 WHERE USER_ID = $4 AND ID = $5`

	res, err := db.ExecContext(ctx, query, t.Name, t.Scopes, t.Expires, t.UserID, t.ID)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return database.ErrUserDoesNotHaveThisID
	}

	return nil
}

func (db *SqliteDatabase) DeleteUserAccessToken(ctx context.Context, userID int, id int) error {

	query := `DELETE FROM PON_USER_ACCESS_TOKEN WHERE USER_ID = $1 AND ID = $2`

	_, err := db.ExecContext(ctx, query, userID, id)

	return err
}
