package main

import (
	"context"
	"fmt"
	"os"

	"github.com/naren-chakraview/dim/internal/daemon"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/spf13/cobra"
)

var routeCmd = &cobra.Command{
	Use:   "route",
	Short: "Work with recorded routes",
}

var routeExportCmd = &cobra.Command{
	Use:   "export <route>",
	Short: "Print a recorded route's current definition as YAML (audit copy)",
	Long: "Reads the route's current recorded version from the instance database and prints it as YAML. " +
		"The output is an audit copy: it is a fragment (routes: {name: spec}) and does not include the " +
		"sources and sinks the route names. Requires DIM_DATABASE_URL.",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dsn := os.Getenv(daemon.DatabaseURLEnv)
		if dsn == "" {
			return fmt.Errorf("route export needs the instance database: set %s", daemon.DatabaseURLEnv)
		}
		ctx := context.Background()
		store, err := pgstore.Open(ctx, dsn)
		if err != nil {
			return err
		}
		defer store.Close()
		out, err := store.ExportRoute(ctx, args[0])
		if err != nil {
			return err
		}
		_, err = cmd.OutOrStdout().Write(out)
		return err
	},
}

func init() {
	routeCmd.AddCommand(routeExportCmd)
	rootCmd.AddCommand(routeCmd)
}
