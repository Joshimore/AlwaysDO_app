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

		deletedTask := tasks[index].Title

		tasks = append(tasks[:index], tasks[index+1:]...)

		err = storage.SaveTasks(path, tasks)
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Error saving task", err)
			return
		}

		fmt.Println("Task successfully deleted:", deletedTask)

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
