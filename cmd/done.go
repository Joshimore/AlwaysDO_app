/*
Copyright © 2026  Joshimore <https://github.com/Joshimore/AlwaysDO_app>
*/

package cmd

import (
	"alwaysdo/internal/storage"
	"alwaysdo/internal/todo"
	"fmt"
	"github.com/spf13/cobra"
	"strconv"
	"time"
)

// doneCmd represents the done command
var doneCmd = &cobra.Command{
	Use:   "done <id>",
	Short: "Mark a task as done",
	Long:  `Mark an existing task as completed by its ID`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])

		if err != nil {
			return fmt.Errorf("Invalid task ID: %w", err)
		}

		tasks, err := storage.LoadTasks(tasksPath)
		if err != nil {
			return fmt.Errorf("Error loading tasks: %w", err)
		}

		index, found := todo.FindTask(tasks, id)

		if !found {
			return fmt.Errorf("Task not found")
		}

		if tasks[index].Done {
			fmt.Println("Task is already completed.")
			return nil
		}

		tasks[index].Done = true

		now := time.Now()

		tasks[index].CompletedAt = &now

		err = storage.SaveTasks(tasksPath, tasks)
		if err != nil {
			return err

		}

		fmt.Println("Task successfully completed:", tasks[index].Title)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// doneCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// doneCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
