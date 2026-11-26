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
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.Atoi(args[0])

		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Invalid task ID:", err)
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

		if tasks[index].Done {
			fmt.Println("Task is already completed.")
			return
		}

		tasks[index].Done = true

		now := time.Now()

		tasks[index].CompletedAt = &now

		err = storage.SaveTasks(path, tasks)
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), err)
		}

		fmt.Println("Task successfully completed:", tasks[index].Title)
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
