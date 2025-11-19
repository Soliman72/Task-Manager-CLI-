package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"taskmanager/task"
	"time"
)

// FileStorage handles saving and loading tasks from a JSON file
type FileStorage struct {
	filename string
}

// NewFileStorage creates a new FileStorage with the given filename
func NewFileStorage(filename string) *FileStorage {
	return &FileStorage{filename: filename}
}

// StorageTask represents a task in storage
type StorageTask struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Completed   bool    `json:"completed"`
	CreatedAt   string  `json:"created_at"`
	DueDate     *string `json:"due_date"`
}

// saves tasks to JSON file
func (fs *FileStorage) Save(tm *task.TaskManager) error {
	tasks := tm.ListTasks()
	storageTasks := make([]StorageTask, 0, len(tasks))

	for _, t := range tasks {
		st := StorageTask{
			ID:          t.ID,
			Title:       t.Title,
			Description: t.Description,
			Completed:   t.Completed,
			CreatedAt:   t.CreatedAt.Format(time.RFC3339),
		}
		if t.DueDate != nil {
			dueStr := t.DueDate.Format(time.RFC3339)
			st.DueDate = &dueStr
		}
		storageTasks = append(storageTasks, st)
	}

	data, err := json.MarshalIndent(storageTasks, "", " ")
	if err != nil {
		return fmt.Errorf("failed to marshal tasks: %v", err)
	}
	err = os.WriteFile(fs.filename, data, 0644)

	if err != nil {
		return fmt.Errorf("failed to write file: %v", err)
	}
	return nil
}

// loads tasks from json file
func (fs *FileStorage) Load(tm *task.TaskManager) error {
	data, err := os.ReadFile(fs.filename)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist yet, that's OK
			return nil
		}
		return fmt.Errorf("failed to read file: %v", err)
	}

	var storageTasks []StorageTask
	err = json.Unmarshal(data, &storageTasks)
	if err != nil {
		return fmt.Errorf("failed to unmarshal tasks: %v", err)

	}
	// Clear existing tasks and rebuild
	// In a real app, you'd want to merge more carefully
	maxID := 0
	for _, st := range storageTasks {
		var dueDate *time.Time

		if st.DueDate != nil {
			parsedDue, err := time.Parse(time.RFC3339, *st.DueDate)
			if err == nil {
				dueDate = &parsedDue
			}
		}

		createdAt, _ := time.Parse(time.RFC3339, st.CreatedAt)

		task := &task.Task{
			ID:          st.ID,
			Title:       st.Title,
			Description: st.Description,
			Completed:   st.Completed,
			CreatedAt:   createdAt,
			DueDate:     dueDate,
		}

		tm.AddLoadedTask(task) // We'll need to add this method

		if st.ID > maxID {
			maxID = st.ID
		}
	}

	// Set nextID to be one more than the maximum ID found
	tm.SetNextID(maxID + 1) // We'll need to add this method too
	return nil
}
