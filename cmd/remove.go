package cmd

import (
	"fmt"
	"tracky/db"

	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove [event_name]",
	Short: "Remove an event occurrence",
	Long:  "Remove an event occurrence by name.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) < 1 {
			return fmt.Errorf("event name argument missing")
		}
		eventName := args[0]

		database, err := db.ConnectToDB()
		if err != nil {
			return fmt.Errorf("error connecting to database: %v", err)
		}
		defer database.Close()

		_, err = database.Exec("DELETE FROM events WHERE name = ?", eventName)
		if err != nil {
			return fmt.Errorf("error removing event occurrence: %v", err)
		}

		fmt.Printf("Successfully removed event of type '%s'\n", eventName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}