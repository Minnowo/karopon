-- A free text note on a saved food, such as its brand or how it is cooked.
ALTER TABLE PON_USER_FOOD ADD COLUMN NOTE TEXT NOT NULL DEFAULT '';
