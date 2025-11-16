package cmd

import (
	"fmt"
	"time"
	"tracky/db"

	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Show details about a specific event type",
	Long:  "Show details about a specific event type.",
	RunE: func(cmd *cobra.Command, args []string) error {
		database, err := db.ConnectToDB()
		if err != nil {
			return fmt.Errorf("error connecting to database: %v", err)
		}
		defer database.Close()

		// If no event name is provided, list all event types
		if len(args) < 1 {
			rows, err := database.Query(`
				SELECT name, MAX(date) as most_recent_date, COUNT(*) AS event_count 
				FROM events
				GROUP BY name
				ORDER BY event_count DESC
			`)
			if err != nil {
				return fmt.Errorf("error listing event types: %v", err)
			}

			// Process and display the result as needed
			for rows.Next() {
				var name string
				var mostRecentDateStr string
				var eventCount int

				if err := rows.Scan(&name, &mostRecentDateStr, &eventCount); err != nil {
					return fmt.Errorf("error scanning row: %v", err)
				}
				
				mostRecentDate, err := time.Parse("2006-01-02 15:04:05 -0700 MST", mostRecentDateStr)
                if err != nil {
                    mostRecentDate, err = time.Parse(time.RFC3339, mostRecentDateStr)
                    if err != nil {
                        mostRecentDate, err = time.Parse("2006-01-02", mostRecentDateStr)
                        if err != nil {
                            return fmt.Errorf("error parsing date: %v", err)
                        }
                    }
                }

				now := time.Now()
				daysSince := int(now.Sub(mostRecentDate).Hours() / 24)
				// Format date as YYYY-MM-DD
                formattedDate := mostRecentDate.Format("2006-01-02")
                fmt.Printf("• %-10s | Last: %-10s | Count: %d | Days Since: %d\n", name, formattedDate, eventCount, daysSince)
			}
			return nil
		}

		eventName := args[0]
		
		rows, err := database.Query("SELECT * FROM events WHERE name = ? ORDER BY date DESC", eventName)
		if err != nil {
			return fmt.Errorf("error showing event details: %v", err)
		}

		// Process and display the result as needed
		for rows.Next() {
			var id int
			var name string
			var description string
			var dateStr string

			if err := rows.Scan(&id, &name, &description, &dateStr); err != nil {
				return fmt.Errorf("error scanning row: %v", err)
			}
			formattedDate, err := time.Parse("2006-01-02 15:04:05 -0700 MST", dateStr)
            if err != nil {
                formattedDate, err = time.Parse(time.RFC3339, dateStr)
                if err != nil {
                    formattedDate, err = time.Parse("2006-01-02", dateStr)
                    if err != nil {
                        return fmt.Errorf("error parsing date: %v", err)
                    }
                }
            }
            
            formattedDateStr := formattedDate.Format("2006-01-02")
			fmt.Printf("ID: %d | Name: %s | Description: %s | Date: %s\n", id, name, description, formattedDateStr)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}