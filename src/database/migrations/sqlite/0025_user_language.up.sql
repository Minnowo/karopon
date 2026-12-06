-- The UI language the user picked, such as 'en' or 'ja'. Empty follows the browser.
ALTER TABLE PON_USER
ADD COLUMN LANGUAGE TEXT NOT NULL DEFAULT '';
