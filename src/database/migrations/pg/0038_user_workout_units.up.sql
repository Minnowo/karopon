-- The units new weighted and distance steps start with, chosen in the settings.
ALTER TABLE PON.USER ADD COLUMN WEIGHT_UNIT TEXT NOT NULL DEFAULT 'kg';
ALTER TABLE PON.USER ADD COLUMN DISTANCE_UNIT TEXT NOT NULL DEFAULT 'km';
