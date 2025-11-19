package task

import (
	"fmt"
	"time"
)

type Task struct {
	ID          int
	Title       string
	Description string
	Completed   bool
	CreatedAt   time.Time
	DueDate     *time.Time // Using pointer to handle optional field
}

func NewTask(id int, title, description string, dueDate *time.Time) *Task {
	return &Task{
		ID:          id,
		Title:       title,
		Description: description,
		Completed:   false,
		CreatedAt:   time.Now(),
		DueDate:     dueDate,
	}
}

// MarkComplete marks a task as completed
func (t *Task) MarkComplete() {
	t.Completed = true
}

// format TaskDetails returns a formatted string of the task details
func (t *Task) String() string {

	status := "❌ Incomplete"
	if t.Completed {
		status = "✅ Completed"
	}
	dueDateStr := "No due date"
	if t.DueDate != nil {
		dueDateStr = t.DueDate.Format("2006-01-02")
	}

	return fmt.Sprintf(
		"[%d] %s\n   Description: %s\n   Status: %s\n   Created: %s\n   Due: %s\n",
		t.ID, t.Title, t.Description, status,
		t.CreatedAt.Format("2006-01-02 15:04"), dueDateStr,
	)
}

// check if task is overdue ( due date is before current time and task is not completed)
func (t *Task) IsOverdue() bool {
	if t.DueDate == nil || t.Completed {
		return false
	}
	return time.Now().After(*t.DueDate)
}
