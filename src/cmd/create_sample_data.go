package cmd

import (
	"context"
	"karopon/src/database"
	"karopon/src/database/connection"

	"github.com/urfave/cli/v3"
)

func CmdCreateSampleData(ctx context.Context, c *cli.Command) error {

	dbconn := c.Value("database-conn").(string)
	vendorStr := c.Value("database-vendor").(string)
	username := c.Value("username").(string)
	seed := c.Uint64("rand")
	days := c.Int("days")

	conn, err := connection.ConnectStr(context.Background(), vendorStr, dbconn)

	if err != nil {
		return err
	}

	if err := conn.Migrate(ctx); err != nil {
		return err
	}

	if err := database.CreateSampleData(ctx, conn, username, seed, days); err != nil {
		return err
	}

	return nil
}
