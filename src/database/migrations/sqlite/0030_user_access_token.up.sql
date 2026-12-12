-- Personal access tokens: long-lived tokens a user makes for an AI app or a script, each limited
-- to its scopes. Only the SHA-256 hash of the token's nonce is kept.
CREATE TABLE IF NOT EXISTS PON_USER_ACCESS_TOKEN (
    ID                  INTEGER PRIMARY KEY AUTOINCREMENT,
    USER_ID             INTEGER NOT NULL,
    CREATED             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    NAME                TEXT NOT NULL,
    TOKEN               BLOB NOT NULL UNIQUE CHECK (LENGTH(TOKEN) = 32),

    -- Areas and levels, e.g. "food:read,workout:write".
    SCOPES              TEXT NOT NULL DEFAULT '',

    -- The zero time means never: a token that does not expire, or was never used.
    EXPIRES             TIMESTAMP NOT NULL,
    LAST_USED           TIMESTAMP NOT NULL,

    FOREIGN KEY (USER_ID) REFERENCES PON_USER(ID)
);

CREATE INDEX IF NOT EXISTS idx_useraccesstoken_user ON PON_USER_ACCESS_TOKEN (USER_ID);
