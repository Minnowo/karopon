package sqlite

import (
	"context"
	"fmt"
	"karopon/src/database"
)

var sqliteUpMigrations = []database.Migration{
	database.NewFileMigration(database.VERSION_NONE, 0, "sqlite/0001_system"),
	database.NewFileMigration(0, 1, "sqlite/0002_session_user_agent"),
	database.NewFileMigration(1, 2, "sqlite/0003_foodlog_eventlog_delete_cascade"),
	database.NewFileMigration(2, 3, "sqlite/0004_event_log_trailing_rows"),
	database.NewFileMigration(3, 4, "sqlite/0005_day_time_offset"),
	database.NewFileMigration(4, 5, "sqlite/0006_dashboard"),
	database.NewFileMigration(5, 6, "sqlite/0007_tag_color"),
	database.NewFileMigration(6, 7, "sqlite/0008_user_photo"),
	database.NewFileMigration(7, 8, "sqlite/0009_user_settings"),
	database.NewFileMigration(8, 9, "sqlite/0010_user_settings"),
	database.NewFileMigration(9, 10, "sqlite/0011_fix_goal_unique_index"),
	database.NewFileMigration(10, 11, "sqlite/0012_bodylog_dynamic_shape"),
	database.NewFileMigration(11, 12, "sqlite/0013_goal_target_metric"),
	database.NewFileMigration(12, 13, "sqlite/0014_activity_reminder"),
	database.NewFileMigration(13, 14, "sqlite/0015_reminder_activity_mode"),
	database.NewFileMigration(14, 15, "sqlite/0016_reminder_alarm_mode"),
	database.NewFileMigration(15, 16, "sqlite/0017_workout"),
	database.NewFileMigration(16, 17, "sqlite/0018_user_custom_css"),
	database.NewFileMigration(17, 18, "sqlite/0019_timespan_tag_delete_cascade"),
	database.NewFileMigration(18, 19, "sqlite/0020_drop_user_photo"),
	database.NewFileMigration(19, 20, "sqlite/0021_recompute_net_carbs"),
	database.NewFileMigration(20, 21, "sqlite/0022_fix_session_expire"),
	database.NewFileMigration(21, 22, "sqlite/0023_fix_settings_ranges"),
	database.NewFileMigration(22, 23, "sqlite/0024_drop_workout_tags"),
	database.NewFileMigration(23, 24, "sqlite/0025_user_language"),
	database.NewFileMigration(24, 25, "sqlite/0026_workout_units"),
	database.NewFileMigration(25, 26, "sqlite/0027_user_workout_units"),
	database.NewFileMigration(26, 27, "sqlite/0028_workoutlog_step_exercise_index"),
	database.NewFileMigration(27, 28, "sqlite/0029_workout_plan"),
	database.NewFileMigration(28, 29, "sqlite/0030_user_access_token"),
	database.NewFileMigration(29, 30, "sqlite/0031_user_food_note"),
}

func (db *SqliteDatabase) GetMigrationMaxVersion() database.Version {

	last := len(sqliteUpMigrations) - 1

	return sqliteUpMigrations[last].ToVersion
}

func (db *SqliteDatabase) Migrate(ctx context.Context) error {

	version, err := db.GetVersion(ctx)

	if err != nil {

		if SQLiteErrorNoSuchTable.Is(err) {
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

	newVersion, err := database.RunUpMigrations(ctx, db, database.Version(version), sqliteUpMigrations)

	// should be used even if an error happens
	db.version = newVersion

	if err != nil {
		return err
	}

	return nil
}
