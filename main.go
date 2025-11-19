package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"taskmanager/storage"
	"taskmanager/task"
	"time"
)

func main() {
	// Initialize components
	taskManager := task.NewTaskManager()
	fileStorage := storage.NewFileStorage("tasks.json")

	// Load existing tasks
	err := fileStorage.Load(taskManager)
	if err != nil {
		fmt.Printf("Warning: Could not load tasks: %v\n", err)
	}

	// Display welcome message
	fmt.Println("🚀 Welcome to Go Task Manager!")
	fmt.Println("A simple CLI task management application")

	// Main program loop
	scanner := bufio.NewScanner(os.Stdin)
	for {
		displayMenu()
		fmt.Print("Choose an option: ")

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		switch input {
		case "1":
			addTaskHandler(scanner, taskManager)
		case "2":
			listTasksHandler(taskManager)
		case "3":
			completeTaskHandler(scanner, taskManager)
		case "4":
			deleteTaskHandler(scanner, taskManager)
		case "5":
			taskManager.PrintStats()
		case "6":
			listPendingHandler(taskManager)
		case "7":
			listOverdueHandler(taskManager)
		case "8", "q", "quit", "exit":
			// Save before exiting
			if err := fileStorage.Save(taskManager); err != nil {
				fmt.Printf("Error saving tasks: %v\n", err)
			} else {
				fmt.Println("Tasks saved successfully!")
			}
			fmt.Println("👋 Goodbye!")
			return
		default:
			fmt.Println("❌ Invalid option. Please try again.")
		}

		// Save after each operation
		if err := fileStorage.Save(taskManager); err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
		}

		fmt.Println() // Add spacing
	}
}

func displayMenu() {
	fmt.Println("\n📋 Main Menu:")
	fmt.Println("1. Add new task")
	fmt.Println("2. List all tasks")
	fmt.Println("3. Complete task")
	fmt.Println("4. Delete task")
	fmt.Println("5. Show statistics")
	fmt.Println("6. List pending tasks")
	fmt.Println("7. List overdue tasks")
	fmt.Println("8. Quit")
}

func addTaskHandler(scanner *bufio.Scanner, tm *task.TaskManager) {
	fmt.Print("Enter task title: ")
	scanner.Scan()
	title := strings.TrimSpace(scanner.Text())

	if title == "" {
		fmt.Println("❌ Title cannot be empty!")
		return
	}

	fmt.Print("Enter task description: ")
	scanner.Scan()
	description := strings.TrimSpace(scanner.Text())

	fmt.Print("Enter due date (YYYY-MM-DD) or leave empty: ")
	scanner.Scan()
	dueInput := strings.TrimSpace(scanner.Text())

	var dueDate *time.Time
	if dueInput != "" {
		parsedDue, err := time.Parse("2006-01-02", dueInput)
		if err != nil {
			fmt.Println("❌ Invalid date format. Using no due date.")
		} else {
			dueDate = &parsedDue
		}
	}

	id := tm.AddTask(title, description, dueDate)
	fmt.Printf("✅ Task added successfully with ID: %d\n", id)
}

func listTasksHandler(tm *task.TaskManager) {
	tasks := tm.ListTasks()
	if len(tasks) == 0 {
		fmt.Println("📭 No tasks found.")
		return
	}

	fmt.Printf("\n📋 All Tasks (%d):\n", len(tasks))
	for _, task := range tasks {
		fmt.Print(task.String())
	}
}

func completeTaskHandler(scanner *bufio.Scanner, tm *task.TaskManager) {
	fmt.Print("Enter task ID to complete: ")
	scanner.Scan()
	idStr := strings.TrimSpace(scanner.Text())

	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ Invalid ID format.")
		return
	}

	if err := tm.CompleteTask(id); err != nil {
		fmt.Printf("❌ Error: %v\n", err)
	} else {
		fmt.Println("✅ Task marked as completed!")
	}
}

func deleteTaskHandler(scanner *bufio.Scanner, tm *task.TaskManager) {
	fmt.Print("Enter task ID to delete: ")
	scanner.Scan()
	idStr := strings.TrimSpace(scanner.Text())

	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ Invalid ID format.")
		return
	}

	if err := tm.DeleteTask(id); err != nil {
		fmt.Printf("❌ Error: %v\n", err)
	} else {
		fmt.Println("🗑️ Task deleted successfully!")
	}
}

func listPendingHandler(tm *task.TaskManager) {
	pending := tm.ListPending()
	if len(pending) == 0 {
		fmt.Println("🎉 No pending tasks! You're all caught up!")
		return
	}

	fmt.Printf("\n📝 Pending Tasks (%d):\n", len(pending))
	for _, task := range pending {
		fmt.Print(task.String())
	}
}

func listOverdueHandler(tm *task.TaskManager) {
	overdue := tm.ListOverdue()
	if len(overdue) == 0 {
		fmt.Println("✅ No overdue tasks! Great job!")
		return
	}

	fmt.Printf("\n⚠️ Overdue Tasks (%d):\n", len(overdue))
	for _, task := range overdue {
		fmt.Print(task.String())
	}
}
