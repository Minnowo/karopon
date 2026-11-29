package main

import (
	"context"
	"karopon/src/cmd"
	"karopon/src/database"
	"os"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v3"
)

func main() {

	err := godotenv.Load()

	if err != nil {
		log.Info().Err(err).Msg("Error loading .env file")
	}

	cmd := &cli.Command{
		Name:  "Karopon",
		Usage: "",
		Commands: []*cli.Command{
			{
				Name:        "db",
				Description: "Run stuff on the database",
				Commands: []*cli.Command{
					{
						Name:        "create-sample-data",
						Description: "Create the sample data",
						Action:      cmd.CmdCreateSampleData,
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "database-vendor",
								Aliases:  []string{"V"},
								Usage:    "The database vendor ('sqlite' or 'postgres')",
								Sources:  cli.EnvVars("DATABASE_VENDOR"),
								Required: false,
							},
							&cli.StringFlag{
								Name:     "database-conn",
								Aliases:  []string{"c"},
								Usage:    "The database connection string",
								Sources:  cli.EnvVars("DATABASE_CONN"),
								Required: false,
							},
							&cli.StringFlag{
								Name:     "username",
								Aliases:  []string{"u"},
								Usage:    "The username",
								Required: false,
							},
							&cli.Uint64Flag{
								Name:     "rand",
								Usage:    "The random seed; the same seed makes the same data",
								Value:    database.DefaultSampleSeed,
								Required: false,
							},
							&cli.IntFlag{
								Name:     "days",
								Usage:    "How many days of logs to make, ending today",
								Value:    database.DefaultSampleDays,
								Required: false,
							},
						},
					},
					{
						Name:        "import-fdc-data",
						Description: "Import data from an FDC JSON export. See https://fdc.nal.usda.gov/download-datasets",
						Action:      cmd.CmdCreateFDC,
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "database-vendor",
								Aliases:  []string{"V"},
								Usage:    "The database vendor ('sqlite' or 'postgres')",
								Sources:  cli.EnvVars("DATABASE_VENDOR"),
								Required: false,
							},
							&cli.StringFlag{
								Name:     "database-conn",
								Aliases:  []string{"c"},
								Usage:    "The database connection string",
								Sources:  cli.EnvVars("DATABASE_CONN"),
								Required: false,
							},
							&cli.StringFlag{
								Name:     "name",
								Aliases:  []string{"n"},
								Usage:    "The data source name (eg. Foundation Foods, SR Legacy)",
								Required: true,
							},
							&cli.StringFlag{
								Name:     "url",
								Aliases:  []string{"u"},
								Usage:    "The URL to the data download / data source",
								Required: false,
							},
							&cli.StringFlag{
								Name:     "note",
								Aliases:  []string{"N"},
								Usage:    "Any notes about this data source",
								Required: false,
							},
							&cli.StringFlag{
								Name:     "fdc-dataset",
								Aliases:  []string{"f"},
								Usage:    "The file path to the downloaded JSON file. (not the .zip but the extracted .json)",
								Required: true,
							},
							&cli.BoolFlag{
								Name:     "ignore-errors",
								Aliases:  []string{"e"},
								Usage:    "Continue even with errors importing",
								Required: false,
							},
						},
					},
					{
						Name:        "create-user",
						Description: "Creates a user",
						Action:      cmd.CmdCreateUser,
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "database-vendor",
								Aliases:  []string{"V"},
								Usage:    "The database vendor ('sqlite' or 'postgres')",
								Sources:  cli.EnvVars("DATABASE_VENDOR"),
								Required: false,
							},
							&cli.StringFlag{
								Name:     "database-conn",
								Aliases:  []string{"c"},
								Usage:    "The database connection string",
								Sources:  cli.EnvVars("DATABASE_CONN"),
								Required: false,
							},
							&cli.StringFlag{
								Name:     "username",
								Aliases:  []string{"u"},
								Usage:    "The username",
								Required: true,
							},
							&cli.StringFlag{
								Name:     "password",
								Aliases:  []string{"p"},
								Usage:    "The password",
								Required: true,
							},
						},
					},
					{
						Name:        "export",
						Description: "Export the database as CSV",
						Action:      cmd.CmdExportCsv,
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "database-vendor",
								Aliases:  []string{"V"},
								Usage:    "The database vendor ('sqlite' or 'postgres')",
								Sources:  cli.EnvVars("DATABASE_VENDOR"),
								Required: false,
							},
							&cli.StringFlag{
								Name:     "database-conn",
								Aliases:  []string{"c"},
								Usage:    "The database connection string",
								Sources:  cli.EnvVars("DATABASE_CONN"),
								Required: false,
							},
							&cli.StringFlag{
								Name:     "output-folder",
								Aliases:  []string{"o"},
								Usage:    "The output folder where all the csv files should be saved",
								Sources:  cli.EnvVars("OUTPUT_FOLDER"),
								Required: false,
							},
						},
					},
				},
			},
			{
				Name:        "run",
				Description: "Run the server",
				Action:      cmd.CmdServerMain,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "database-vendor",
						Aliases:  []string{"V"},
						Usage:    "The database vendor ('sqlite' or 'postgres')",
						Sources:  cli.EnvVars("DATABASE_VENDOR"),
						Required: false,
					},
					&cli.StringFlag{
						Name:     "database-conn",
						Aliases:  []string{"c"},
						Usage:    "The database connection string",
						Sources:  cli.EnvVars("DATABASE_CONN"),
						Required: false,
					},
					&cli.StringFlag{
						Name:     "bind",
						Aliases:  []string{"b"},
						Usage:    "The bind address",
						Value:    "0.0.0.0",
						Sources:  cli.EnvVars("BIND_ADDR"),
						Required: false,
					},
					&cli.Int32Flag{
						Name:     "port",
						Aliases:  []string{"p"},
						Usage:    "The port number",
						Value:    9070,
						Sources:  cli.EnvVars("PORT"),
						Required: false,
					},
					&cli.StringFlag{
						Name: "session-secret",
						Usage: "Secret key used to sign session tokens (HMAC-SHA256). " +
							"If unset, a random key is generated and sessions will not survive a restart.",
						Sources:  cli.EnvVars("SESSION_SECRET"),
						Required: false,
					},
					&cli.StringFlag{
						Name:     "log-config-path",
						Usage:    "Set a custom path for the logger config, see https://github.com/Minnowo/log4zero",
						Sources:  cli.EnvVars("LOG_CONFIG_PATH"),
						Value:    "./log.config.json",
						Required: false,
					},
					&cli.BoolFlag{
						Name: "dump-log-config",
						Usage: "Print every logger with its current settings as a log config file, then exit. " +
							"Save the output to --log-config-path and edit it to change log levels.",
						Required: false,
					},
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal().Stack().Err(err).Msg("")
	}

}
