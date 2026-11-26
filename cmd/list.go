/*
Copyright © 2026 Joshimore <https://github.com/Joshimore/AlwaysDO_app>
*/

package cmd

import (
	"alwaysdo/internal/storage"
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"text/tabwriter"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "shows a list of tasks",
	Long:  `Shows all existing tasks in a formatted table`,
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		path := "tasks.json"

		tasks, err := storage.LoadTasks(path)
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Error loading tasks:", err)
			return
		}

		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return
		}

		fmt.Println("Total tasks:", len(tasks))

		writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

		fmt.Fprintln(writer, "ID\tCategory\tTask\tStatus\tCreatedAt\tCompletedAt")

		for elementIndex := range tasks {

			task := tasks[elementIndex]

			status := "Pending"

			if task.Done {
				status = "Completed"
			}

			createdAt := task.CreatedAt.Format("02.01.2006")

			completedAt := "-"

			if task.CompletedAt != nil {
				completedAt = task.CompletedAt.Format("02.01.2006")

			}

			fmt.Fprintf(writer, "%d\t%s\t%s\t%s\t%s\t%s\n",
				task.ID,
				task.Category,
				task.Title,
				status,
				createdAt,
				completedAt,
			)
		}

		writer.Flush()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// listCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// listCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
