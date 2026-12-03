/*
Copyright © 2026 Joshimore <https://github.com/Joshimore/AlwaysDO_app>
*/

package cmd

import (
	"alwaysdo/internal/storage"
	"alwaysdo/internal/todo"
	"fmt"
	"github.com/spf13/cobra"
	"strings"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add <your task>",
	Short: "A command to add a task to the list",

	RunE: func(cmd *cobra.Command, args []string) error {

		title := strings.TrimSpace(args[0])

		if title == "" {
			return fmt.Errorf("task title cannot be empty")
		}

		category, err := cmd.Flags().GetString("category")
		if err != nil {
			return fmt.Errorf("Error getting category: %w", err)

		}

		category = strings.TrimSpace(category)
		if category == "" {
			return fmt.Errorf("category cannot be empty")
		}

		tasks, err := storage.LoadTasks(tasksPath)

		if err != nil {
			return fmt.Errorf("Error loading tasks: %w", err)

		}

		id := todo.NextID(tasks)

		newTask := todo.NewTask(id, title, category)
		tasks = append(tasks, newTask)

		err = storage.SaveTasks(tasksPath, tasks)
		if err != nil {
			return fmt.Errorf("Error, while saving tasks: %w", err)

		}

		fmt.Println("New task successfully added:", newTask.Title)

		return nil

	},

	Args: cobra.ExactArgs(1),
}

func init() {
	rootCmd.AddCommand(addCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// addCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// addCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")

	addCmd.Flags().StringP("category", "c", "general", "Task category")
}
