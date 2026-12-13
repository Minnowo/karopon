package userreg

import (
	"context"
	"karopon/src/constants"
	"karopon/src/database"
	"strings"
	"time"
)

// AccessTokenPrefix starts every personal access token.
const AccessTokenPrefix = constants.ACCESS_TOKEN_PREFIX

// accessTokenUseInterval is how often a token's last use is written: at most once in this time, so
// a busy client does not write to the database on every request.
const accessTokenUseInterval = time.Minute

// NewAccessToken makes a personal access token for the user and returns it, written out, with its
// saved row. The written token is shown to the user once and never stored. A zero expires means it
// never expires.
func (u *UserRegistry) NewAccessToken(
	ctx context.Context,
	userID int,
	name string,
	scopes database.AccessScopes,
	expires time.Time,
) (string, database.TblUserAccessToken, error) {

	var token AccessToken

	token.New(u.hmacKey)
	hash := token.Hash()

	row := database.TblUserAccessToken{
		UserID:  userID,
		Name:    name,
		Token:   hash[:],
		Scopes:  scopes.String(),
		Created: database.TimeMillis(time.Now()),
		Expires: database.TimeMillis(expires),
	}

	id, err := u.db.AddUserAccessToken(ctx, &row)
	if err != nil {
		log.Error().Err(err).Msg("unable to add access token to the database")

		return "", database.TblUserAccessToken{}, err
	}

	row.ID = id

	return AccessTokenPrefix + token.String(), row, nil
}

// CheckAccessToken returns the user and scopes of a personal access token, or false when the token
// is malformed, not signed with this server's key, revoked or expired.
func (u *UserRegistry) CheckAccessToken(
	ctx context.Context,
	tokenStr string,
) (*database.TblUser, database.AccessScopes, bool) {

	raw, ok := strings.CutPrefix(tokenStr, AccessTokenPrefix)
	if !ok {
		return nil, database.AccessScopes{}, false
	}

	var token AccessToken

	if err := token.FromString(raw); err != nil || !token.Verify(u.hmacKey) {
		return nil, database.AccessScopes{}, false
	}

	var row database.TblUserAccessToken

	if err := u.db.LoadUserAccessTokenByHash(ctx, token.HashBytes(), &row); err != nil {
		return nil, database.AccessScopes{}, false
	}

	now := time.Now()

	if !row.Expires.Time().IsZero() && row.Expires.Time().Before(now) {
		return nil, database.AccessScopes{}, false
	}

	scopes, err := database.ParseAccessScopes(row.Scopes)
	if err != nil {
		log.Error().Err(err).Int("tokenID", row.ID).Msg("stored access token scopes do not parse")

		return nil, database.AccessScopes{}, false
	}

	if now.Sub(row.LastUsed.Time()) >= accessTokenUseInterval {
		if err := u.db.SetUserAccessTokenLastUsed(ctx, row.ID, database.TimeMillis(now)); err != nil {
			log.Warn().Err(err).Int("tokenID", row.ID).Msg("could not record access token use")
		}
	}

	user, ok := u.GetUserBySession(ctx, Session{userID: row.UserID})
	if !ok {
		return nil, database.AccessScopes{}, false
	}

	return user, scopes, true
}
