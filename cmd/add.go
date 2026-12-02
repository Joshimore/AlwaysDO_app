/*
Copyright © 2026 Joshimore <https://github.com/Joshimore/AlwaysDO_app>
*/

package cmd

import (
	"alwaysdo/internal/storage"
	"alwaysdo/internal/todo"
	"fmt"
	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add <your task>",
	Short: "A command to add a task to the list",

	Run: func(cmd *cobra.Command, args []string) {

		category, err := cmd.Flags().GetString("category")
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Error getting category:", err)
			return
		}

		path := "tasks.json"

		tasks, err := storage.LoadTasks(path)

		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Error loading tasks:", err)
			return
		}

		id := todo.NextID(tasks)

		newTask := todo.NewTask(id, args[0], category)
		tasks = append(tasks, newTask)

		err = storage.SaveTasks(path, tasks)
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Error, while saving tasks:", err)
			return
		}

		fmt.Println("New task successfully added:", newTask.Title)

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
