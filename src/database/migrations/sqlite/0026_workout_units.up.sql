-- Units of weighted and distance steps become a fixed list (kg, lb; m, km, mi, yd),
-- other step kinds have none. Old free text is mapped by a rough guess, good enough for
-- the few existing users: for weights "p" is pounds, else "k" is kilograms, else pounds;
-- for distances "mi" is miles, else "y" yards, else "k" kilometres, else "m" metres,
-- else kilometres. Every valid unit maps to itself, so running this twice changes nothing.
-- LIKE ignores ASCII case in SQLite.

UPDATE PON_USER_WORKOUTLOG_STEP
SET UNIT = CASE KIND
    WHEN 'weighted' THEN CASE
        WHEN UNIT LIKE '%p%' THEN 'lb'
        WHEN UNIT LIKE '%k%' THEN 'kg'
        ELSE 'lb'
    END
    WHEN 'distance' THEN CASE
        WHEN UNIT LIKE '%mi%' THEN 'mi'
        WHEN UNIT LIKE '%y%' THEN 'yd'
        WHEN UNIT LIKE '%k%' THEN 'km'
        WHEN UNIT LIKE '%m%' THEN 'm'
        ELSE 'km'
    END
    ELSE ''
END;

-- The same guess for every step inside each workout's structure blob:
-- {"sets": [{"steps": [{"kind": ..., "unit": ...}, ...]}, ...], ...}.
-- Each sets and steps array is rebuilt in its original order with the new unit.
UPDATE PON_USER_WORKOUT
SET STRUCTURE = json_set(STRUCTURE, '$.sets', (
    SELECT json_group_array(json_set(sets.value, '$.steps', (
        SELECT json_group_array(CASE
            WHEN json_type(steps.value) <> 'object' THEN steps.value
            ELSE json_set(steps.value, '$.unit', CASE json_extract(steps.value, '$.kind')
                WHEN 'weighted' THEN CASE
                    WHEN COALESCE(json_extract(steps.value, '$.unit'), '') LIKE '%p%' THEN 'lb'
                    WHEN COALESCE(json_extract(steps.value, '$.unit'), '') LIKE '%k%' THEN 'kg'
                    ELSE 'lb'
                END
                WHEN 'distance' THEN CASE
                    WHEN COALESCE(json_extract(steps.value, '$.unit'), '') LIKE '%mi%' THEN 'mi'
                    WHEN COALESCE(json_extract(steps.value, '$.unit'), '') LIKE '%y%' THEN 'yd'
                    WHEN COALESCE(json_extract(steps.value, '$.unit'), '') LIKE '%k%' THEN 'km'
                    WHEN COALESCE(json_extract(steps.value, '$.unit'), '') LIKE '%m%' THEN 'm'
                    ELSE 'km'
                END
                ELSE ''
            END)
        END)
        FROM (SELECT value FROM json_each(sets.value, '$.steps') ORDER BY key) AS steps
    )))
    FROM (SELECT value FROM json_each(STRUCTURE, '$.sets') ORDER BY key) AS sets
))
WHERE json_valid(STRUCTURE) AND json_type(STRUCTURE, '$.sets') = 'array';
