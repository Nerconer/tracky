package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
    Use:   "tracky",
    Short: "tracky is a cli tool for managing and tracking events",
    Long:  "tracky is a cli tool for managing and tracking events - adding, removing, and listing events.",
    Run: func(cmd *cobra.Command, args []string) {

    },
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintf(os.Stderr, "Oops. An error while executing Tracky '%s'\n", err)
        os.Exit(1)
    }
}