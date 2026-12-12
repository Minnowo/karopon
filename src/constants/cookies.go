package constants

var SESSION_COOKIE string = "session"
var SESSION_VALID_COOKIE string = "ponponpon"
var SESSION_AUTH_HEADER string = "Auth-Token"

// ACCESS_TOKEN_PREFIX starts every personal access token, so it is never mistaken for a session
// token and is easy to spot if it leaks.
const ACCESS_TOKEN_PREFIX = "kp_"
