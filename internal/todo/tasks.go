/*
Copyright © 2026 Joshimore <https://github.com/Joshimore/AlwaysDO_app>
*/

package todo

import (
	"time"
)

func NewTask(id int, title, category string) Task {

	task := Task{
		ID:        id,
		Title:     title,
		Category:  category,
		CreatedAt: time.Now(),
	}

	return task

}

func NextID(tasks []Task) int {

	maxID := 0

	for i := 0; i < len(tasks); i++ {

		if tasks[i].ID > maxID {
			maxID = tasks[i].ID
		}
	}

	return maxID + 1

}

func FindTask(tasks []Task, id int) (int, bool) {
	for elementIndex, task := range tasks {
		if id == task.ID {
			return elementIndex, true
		}

	}
	return -1, false
}

func FilterTasks(tasks []Task, category, statusFilter string) []Task {
	if category == "" && statusFilter == "" {
		return tasks
	}

	filteredTasks := make([]Task, 0)

	for elementIndex := range tasks {
		task := tasks[elementIndex]

		if category != "" && task.Category != category {
			continue
		}

		if statusFilter == "pending" && task.Done {
			continue
		}

		if statusFilter == "completed" && !task.Done {
			continue
		}

		filteredTasks = append(filteredTasks, task)
	}

	return filteredTasks
}
