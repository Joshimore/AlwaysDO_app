/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"alwaysdo/internal/storage"
	"alwaysdo/internal/todo"
	"github.com/spf13/cobra"
)

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:   "edit <id> <new title>",
	Short: "Edit an existing task",
	Long: `Update the title of an existing task by its ID.`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Invalid task ID:", err)
			return
		}

		newTitle := strings.TrimSpace(args[1])

		if newTitle == ""{
			fmt.Fprintln(cmd.ErrOrStderr(), "Task title cannot be empty.")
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

		oldTitle := tasks[index].Title
		tasks[index].Title = newTitle

		err = storage.SaveTasks(path, tasks)
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Error saving task", err)
			return
		}

		fmt.Printf("Task successfully updated: %s -> %s\n", oldTitle, newTitle)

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
}
