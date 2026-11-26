/*
Copyright © 2026 Joshimore <https://github.com/Joshimore/AlwaysDO_app>
*/

package todo

import (
	"time"
)

type Task struct {
	ID          int
	Category    string
	Title       string
	Done        bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}
