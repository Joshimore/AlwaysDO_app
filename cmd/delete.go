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
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "delete a task",
	Long:  `Delete an existing task by its ID.`,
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

		deletedTask := tasks[index].Title

		tasks = append(tasks[:index], tasks[index+1:]...)

		err = storage.SaveTasks(tasksPath, tasks)
		if err != nil {
			return fmt.Errorf("Error saving task: %w", err)

		}

		fmt.Println("Task successfully deleted:", deletedTask)

		return nil

	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// deleteCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// deleteCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
