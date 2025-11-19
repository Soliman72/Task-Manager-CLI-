package task

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// TaskManager manages a collection of tasks
type TaskManager struct {
	tasks  map[int]*Task
	nextID int
}

// create a new TaskManager instance
func NewTaskManager() *TaskManager {
	return &TaskManager{
		tasks:  make(map[int]*Task),
		nextID: 1,
	}
}

// adds a new task to the manager
func (tm *TaskManager) AddTask(title, description string, dueDate *time.Time) int {
	id := tm.nextID
	tm.tasks[id] = NewTask(id, title, description, dueDate)
	tm.nextID++
	return id
}

// lists all tasks
func (tm *TaskManager) ListTasks() []*Task {
	tasks := make([]*Task, 0, len(tm.tasks))
	for _, task := range tm.tasks {
		tasks = append(tasks, task)
	}

	// Sort bu ID
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})

	return tasks
}

// retrieve a task by its ID
func (tm *TaskManager) GetTask(id int) (*Task, error) {

	task, exist := tm.tasks[id]
	if !exist {
		return nil, errors.New("task not found")
	}
	return task, nil

}

// returns only incomplete tasks
func (tm *TaskManager) ListPending() []*Task {
	var tasks []*Task
	for _, task := range tm.tasks {
		if !task.Completed {

			tasks = append(tasks, task)
		}
	}

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})

	return tasks
}

// returns overdue tasks
func (tm *TaskManager) ListOverdue() []*Task {
	var overdueTasks []*Task
	for _, task := range tm.tasks {
		if task.IsOverdue() {
			overdueTasks = append(overdueTasks, task)
		}
	}

	sort.Slice(overdueTasks, func(i, j int) bool {
		return overdueTasks[i].ID < overdueTasks[j].ID
	})

	return overdueTasks
}

// removes a task by ID
func (tm *TaskManager) DeleteTask(id int) error {
	_, exist := tm.tasks[id]
	if !exist {
		return errors.New("Task not found ")
	}
	delete(tm.tasks, id)
	return nil
}

// marks task as completed
func (tm *TaskManager) CompleteTask(id int) error {
	task, exist := tm.tasks[id]
	if !exist {
		return errors.New("Task not found ")
	}
	task.MarkComplete()
	return nil
}

// returns statistics about tasks
func (tm *TaskManager) Stats() (total, completed, pending, overdue int) {
	total = len(tm.tasks)
	for _, task := range tm.tasks {
		if task.Completed {
			completed++
		} else {
			pending++
		}
		if task.IsOverdue() {
			overdue++
		}
	}
	return
}

// PrintStats displays task statistics
func (tm *TaskManager) PrintStats() string {
	total, completed, pending, overdue := tm.Stats()
	return fmt.Sprintf("Total Tasks: %d\nCompleted: %d\nPending: %d\nOverdue: %d\n",
		total, completed, pending, overdue)
}

// AddLoadedTask is used by storage to add pre-existing tasks
func (tm *TaskManager) AddLoadedTask(task *Task) {
	tm.tasks[task.ID] = task
}

// SetNextID sets the next ID for the task manager
func (tm *TaskManager) SetNextID(id int) {
	tm.nextID = id
}
