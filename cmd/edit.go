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
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Invalid task ID:", err)
			return
		}

		newTitle := ""
		titleProvided := len(args) == 2

		if titleProvided {
			newTitle = strings.TrimSpace(args[1])

			if newTitle == "" {
				fmt.Fprintln(cmd.ErrOrStderr(), "Task title cannot be empty.")
				return
			}
		}

		category, err := cmd.Flags().GetString("category")
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Error getting category:", err)
			return
		}

		categoryProvided := cmd.Flags().Changed("category")

		if categoryProvided {
			category = strings.TrimSpace(category)

			if category == "" {
				fmt.Fprintln(cmd.ErrOrStderr(), "Category cannot be empty.")
				return
			}
		}

		if !titleProvided && !categoryProvided {
			fmt.Fprintln(cmd.ErrOrStderr(), "Nothing to update.")
			return
		}

		path := "tasks.json"

		tasks, err := storage.LoadTasks(path)

		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Error loading tasks:", err)
			return
		}

		index, found := todo.FindTask(tasks, id)
		if !found {
			fmt.Fprintln(cmd.ErrOrStderr(), "Task not found")
			return
		}

		if titleProvided {
			tasks[index].Title = newTitle
		}

		if categoryProvided {
			tasks[index].Category = category
		}

		err = storage.SaveTasks(path, tasks)
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Error saving task", err)
			return
		}

		fmt.Println("Task successfully updated:", tasks[index].Title)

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
