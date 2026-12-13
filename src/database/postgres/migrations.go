package postgres

import (
	"context"
	"fmt"
	"karopon/src/database"
)

var postgresUpMigrations = []database.Migration{
	database.NewFileMigration(database.VERSION_NONE, 0, "pg/0001_system"),
	database.NewFileMigration(0, 1, "pg/0002_allow_null_user_food_food_id"),
	database.NewFileMigration(1, 2, "pg/0003_settings_table"),
	database.NewFileMigration(2, 3, "pg/0004_settings_add_cols"),
	database.NewFileMigration(3, 4, "pg/0005_more_settings"),
	database.NewFileMigration(4, 5, "pg/0006_add_more_tables"),
	database.NewFileMigration(5, 6, "pg/0007_3rd_party_database"),
	database.NewFileMigration(6, 7, "pg/0008_goals_table"),
	database.NewFileMigration(7, 8, "pg/0009_goals_rename_comparison"),
	database.NewFileMigration(8, 9, "pg/0010_timespans"),
	database.NewFileMigration(9, 10, "pg/0011_user_session"),
	database.NewFileMigration(10, 11, "pg/0012_user_theme_change"),
	database.NewFileMigration(11, 12, "pg/0013_session_user_agent"),
	database.NewFileMigration(12, 13, "pg/0014_foodlog_eventlog_delete_cascade"),
	database.NewFileMigration(13, 14, "pg/0015_event_log_trailing_rows"),
	database.NewFileMigration(14, 15, "pg/0016_day_time_offset"),
	database.NewFileMigration(15, 16, "pg/0017_dashboard"),
	database.NewFileMigration(16, 17, "pg/0018_tag_color"),
	database.NewFileMigration(17, 18, "pg/0019_user_photo"),
	database.NewFileMigration(18, 19, "pg/0020_user_setting"),
	database.NewFileMigration(19, 20, "pg/0021_user_setting"),
	database.NewFileMigration(20, 21, "pg/0022_fix_goal_unique_index"),
	database.NewFileMigration(21, 22, "pg/0023_bodylog_dynamic_shape"),
	database.NewFileMigration(22, 23, "pg/0024_goal_target_metric"),
	database.NewFileMigration(23, 24, "pg/0025_activity_reminder"),
	database.NewFileMigration(24, 25, "pg/0026_reminder_activity_mode"),
	database.NewFileMigration(25, 26, "pg/0027_reminder_alarm_mode"),
	database.NewFileMigration(26, 27, "pg/0028_workout"),
	database.NewFileMigration(27, 28, "pg/0029_user_custom_css"),
	database.NewFileMigration(28, 29, "pg/0030_timespan_tag_delete_cascade"),
	database.NewFileMigration(29, 30, "pg/0031_drop_user_photo"),
	database.NewFileMigration(30, 31, "pg/0032_recompute_net_carbs"),
	database.NewFileMigration(31, 32, "pg/0033_fix_session_expire"),
	database.NewFileMigration(32, 33, "pg/0034_fix_settings_ranges"),
	database.NewFileMigration(33, 34, "pg/0035_drop_workout_tags"),
	database.NewFileMigration(34, 35, "pg/0036_user_language"),
	database.NewFileMigration(35, 36, "pg/0037_workout_units"),
	database.NewFileMigration(36, 37, "pg/0038_user_workout_units"),
	database.NewFileMigration(37, 38, "pg/0039_workoutlog_step_exercise_index"),
	database.NewFileMigration(38, 39, "pg/0040_workout_plan"),
	database.NewFileMigration(39, 40, "pg/0041_user_access_token"),
	database.NewFileMigration(40, 41, "pg/0042_user_food_note"),
}

func (db *PGDatabase) GetMigrationMaxVersion() database.Version {

	last := len(postgresUpMigrations) - 1

	return postgresUpMigrations[last].ToVersion
}

func (db *PGDatabase) Migrate(ctx context.Context) error {

	version, err := db.GetVersion(ctx)

	if err != nil {

		if PGErrorUndefinedTable.Is(err) {
			version = database.VERSION_NONE
		} else {
			return err
		}
	}

	if version == database.VERSION_UNKNOWN {
		return fmt.Errorf(
			"the database version is unknown, an existing schema exists, but there is no version number: %w",
			database.ErrInvalidDatabaseVersion,
		)
	}

	if version > db.GetMigrationMaxVersion() {
		return fmt.Errorf(
			"the database version is larger than the maximum migration version: %w",
			database.ErrInvalidDatabaseVersion,
		)
	}

	db.version = version

	newVersion, err := database.RunUpMigrations(ctx, db, database.Version(version), postgresUpMigrations)

	// should be used even if an error happens
	db.version = newVersion

	if err != nil {
		return err
	}

	return nil
}
