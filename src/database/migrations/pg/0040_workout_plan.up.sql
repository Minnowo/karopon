-- A training plan: workouts done in turn, for a number of weeks.
CREATE TABLE IF NOT EXISTS PON.USER_PLAN (
    ID                  SERIAL PRIMARY KEY,
    USER_ID             INTEGER NOT NULL REFERENCES PON.USER(ID),
    CREATED             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    NAME                VARCHAR(255) NOT NULL,
    NOTE                TEXT NOT NULL DEFAULT '',

    -- JSON blob holding the plan's weeks, its workouts in order and each week's changes.
    STRUCTURE           TEXT NOT NULL DEFAULT '',

    -- The next workout to do, counting from 1. A WEEK past the plan's last week means it is done.
    WEEK                INTEGER NOT NULL DEFAULT 1,
    SLOT                INTEGER NOT NULL DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_userplan_user ON PON.USER_PLAN (USER_ID);

-- The plan workout a log was run as: the plan, its week and its slot counting from 1.
-- PLAN_WEEK and PLAN_SLOT are 0 for a log run outside a plan.
ALTER TABLE PON.USER_WORKOUTLOG ADD COLUMN IF NOT EXISTS PLAN_ID INTEGER REFERENCES PON.USER_PLAN(ID) ON DELETE SET NULL;
ALTER TABLE PON.USER_WORKOUTLOG ADD COLUMN IF NOT EXISTS PLAN_WEEK INTEGER NOT NULL DEFAULT 0;
ALTER TABLE PON.USER_WORKOUTLOG ADD COLUMN IF NOT EXISTS PLAN_SLOT INTEGER NOT NULL DEFAULT 0;
