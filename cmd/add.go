package cmd

import (
	"fmt"
	"time"
	"tracky/db"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [event_name]",
	Short: "Add a new event occurrence",
	Long:  "Add a new event occurrence with an optional date.",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Validate that event_name argument is provided
		if len(args) < 1 {
			return fmt.Errorf("event name argument missing")
		}
		eventName := args[0]
		fmt.Println("Event Name:", eventName)
		dateStr, _ := cmd.Flags().GetString("date")
		fmt.Println("Date flag value:", dateStr)
		descrStr, _ := cmd.Flags().GetString("description")
		fmt.Println("Description flag value:", descrStr)

		database, err := db.ConnectToDB()
		if err != nil {
			return fmt.Errorf("error connecting to database: %v", err)
		}
		defer database.Close()

		var eventDate time.Time
		if dateStr == "" {
			eventDate = time.Now()
		} else {
			eventDate, err = time.Parse("2006-01-02", dateStr)
			if eventDate.After(time.Now()) {
				return fmt.Errorf("event date cannot be in the future")
			}
			if err != nil {
				return fmt.Errorf("error parsing date: %v", err)
			}
		}

		// Add the event occurrence to the database
		result, err := database.Exec(
			"INSERT INTO events (name, description, date) VALUES (?, ?, ?)",
			eventName, descrStr, eventDate,
		)
		if err != nil {
			return fmt.Errorf("error adding event occurrence: %v", err)
		}

		id, _ := result.LastInsertId()
		fmt.Printf("Successfully added event occurrence with ID %d\n", id)

		return nil
	},
}


func init() {
	addCmd.Flags().StringP("date", "d", "", "Optional date for the event occurrence (format: YYYY-MM-DD)")
	addCmd.Flags().StringP("description", "", "", "Description for the event occurrence")
	rootCmd.AddCommand(addCmd)
}