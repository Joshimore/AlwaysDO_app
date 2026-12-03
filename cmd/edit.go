/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"alwaysdo/internal/storage"
	"alwaysdo/internal/todo"
	"fmt"
	"github.com/spf13/cobra"
	"strconv"
	"strings"
)

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:   "edit <id> [new title]",
	Short: "Edit an existing task",
	Long:  `Update the title or category of an existing task by its ID.`,
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("Invalid task ID: %w", err)

		}

		newTitle := ""
		titleProvided := len(args) == 2

		if titleProvided {
			newTitle = strings.TrimSpace(args[1])

			if newTitle == "" {
				return fmt.Errorf("Task title cannot be empty.")

			}
		}

		category, err := cmd.Flags().GetString("category")
		if err != nil {
			return fmt.Errorf("Error getting category: %w", err)

		}

		categoryProvided := cmd.Flags().Changed("category")

		if categoryProvided {
			category = strings.TrimSpace(category)

			if category == "" {
				return fmt.Errorf("Category cannot be empty.")

			}
		}

		if !titleProvided && !categoryProvided {
			return fmt.Errorf("Nothing to update.")

		}

		tasks, err := storage.LoadTasks(tasksPath)

		if err != nil {
			return fmt.Errorf("Error loading tasks: %w", err)

		}

		index, found := todo.FindTask(tasks, id)
		if !found {
			return fmt.Errorf("Task not found")

		}

		if titleProvided {
			tasks[index].Title = newTitle
		}

		if categoryProvided {
			tasks[index].Category = category
		}

		err = storage.SaveTasks(tasksPath, tasks)
		if err != nil {
			return fmt.Errorf("Error saving task: %w", err)

		}

		fmt.Println("Task successfully updated:", tasks[index].Title)

		return nil

	},
}

func init() {
	rootCmd.AddCommand(editCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// editCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// editCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	editCmd.Flags().StringP("category", "c", "", "Update task category")
}
