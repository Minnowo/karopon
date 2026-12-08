-- Units of weighted and distance steps become a fixed list (kg, lb; m, km, mi, yd),
-- other step kinds have none. Old free text is mapped by a rough guess, good enough for
-- the few existing users: for weights "p" is pounds, else "k" is kilograms, else pounds;
-- for distances "mi" is miles, else "y" yards, else "k" kilometres, else "m" metres,
-- else kilometres. Every valid unit maps to itself, so running this twice changes nothing.

CREATE FUNCTION PON.TMP_GUESS_WORKOUT_UNIT(kind TEXT, unit TEXT) RETURNS TEXT
LANGUAGE SQL IMMUTABLE AS $$
    SELECT CASE kind
        WHEN 'weighted' THEN CASE
            WHEN COALESCE(unit, '') ILIKE '%p%' THEN 'lb'
            WHEN COALESCE(unit, '') ILIKE '%k%' THEN 'kg'
            ELSE 'lb'
        END
        WHEN 'distance' THEN CASE
            WHEN COALESCE(unit, '') ILIKE '%mi%' THEN 'mi'
            WHEN COALESCE(unit, '') ILIKE '%y%' THEN 'yd'
            WHEN COALESCE(unit, '') ILIKE '%k%' THEN 'km'
            WHEN COALESCE(unit, '') ILIKE '%m%' THEN 'm'
            ELSE 'km'
        END
        ELSE ''
    END
$$;

UPDATE PON.USER_WORKOUTLOG_STEP
SET UNIT = PON.TMP_GUESS_WORKOUT_UNIT(KIND, UNIT);

-- The same guess for every step inside each workout's structure blob:
-- {"sets": [{"steps": [{"kind": ..., "unit": ...}, ...]}, ...], ...}.
-- Each sets and steps array is rebuilt in its original order with the new unit.
-- Structures have always been checked to be valid JSON (or empty) before saving. The WHERE uses
-- CASE because Postgres may evaluate AND in any order, and '' is not valid JSON.
UPDATE PON.USER_WORKOUT
SET STRUCTURE = jsonb_set(STRUCTURE::jsonb, '{sets}', (
    SELECT COALESCE(jsonb_agg(
        CASE
            WHEN jsonb_typeof(sets.value -> 'steps') <> 'array' THEN sets.value
            ELSE jsonb_set(sets.value, '{steps}', (
                SELECT COALESCE(jsonb_agg(
                    CASE
                        WHEN jsonb_typeof(steps.value) <> 'object' THEN steps.value
                        ELSE steps.value || jsonb_build_object(
                            'unit',
                            PON.TMP_GUESS_WORKOUT_UNIT(steps.value ->> 'kind', steps.value ->> 'unit')
                        )
                    END
                    ORDER BY steps.ord
                ), '[]'::jsonb)
                FROM jsonb_array_elements(sets.value -> 'steps') WITH ORDINALITY AS steps(value, ord)
            ))
        END
        ORDER BY sets.ord
    ), '[]'::jsonb)
    FROM jsonb_array_elements(STRUCTURE::jsonb -> 'sets') WITH ORDINALITY AS sets(value, ord)
))::text
WHERE CASE WHEN STRUCTURE = '' THEN FALSE ELSE jsonb_typeof(STRUCTURE::jsonb -> 'sets') = 'array' END;

DROP FUNCTION PON.TMP_GUESS_WORKOUT_UNIT(TEXT, TEXT);
