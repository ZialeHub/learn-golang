package todo

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func dbPath() string {
	if path := os.Getenv("TASKS_DB"); path != "" {
		return path
	}
	return "tasks.json"
}

type Task struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	IsCompleted  bool      `json:"isCompleted"`
	CreationDate time.Time `json:"creationDate"`
}

// Display tasks from file
func ListTasks() error {
	file, err := openFile(os.O_RDONLY | os.O_CREATE)
	if err != nil {
		return fmt.Errorf("[list_tasks]: %w", err)
	}
	defer func() { _ = file.Close() }()
	tasks, err := readTasks(file)
	if err != nil {
		return fmt.Errorf("[list_tasks]: %w", err)
	}
	truncate := func(s string, limit int) string {
		if len(s) >= limit && limit > 0 {
			return s[:limit-1] + "."
		}
		return s
	}

	fmt.Printf("|%4s|%20s|%50s|%15s|%15s|\n", "ID", "Name", "Description", "IsCompleted", "CreationDate")
	for _, t := range tasks {
		fmt.Printf("|%4d|%20s|%50s|%15t|%15s|\n", t.ID, truncate(t.Name, 20), truncate(t.Description, 50), t.IsCompleted, t.CreationDate.Format(time.DateOnly))

	}
	return nil
}

// Add a new task to the DB \
// Return an error if the file doesn't exist, is not writable, ...
func AddTask(name string, desc string) error {
	switch {
	case len(strings.TrimSpace(name)) == 0:
		return fmt.Errorf("[add_task]: name %w", ErrNameEmptyValue)
	case len(strings.TrimSpace(desc)) == 0:
		return fmt.Errorf("[add_task]: desc %w", ErrDescEmptyValue)
	default:
		name = strings.TrimSpace(name)
		desc = strings.TrimSpace(desc)
	}
	file, err := openFile(os.O_RDWR | os.O_CREATE)
	if err != nil {
		return fmt.Errorf("[add_task]: %w", err)
	}
	tasks, err := readTasks(file)
	if err != nil {
		return fmt.Errorf("[add_task]: %w", err)
	}
	currentID := 0
	if len(tasks) != 0 {
		currentID = tasks[len(tasks)-1].ID + 1
	}
	tasks = append(tasks, Task{ID: currentID, Name: name, Description: desc, IsCompleted: false, CreationDate: time.Now()})
	if err := writeTasks(file, tasks); err != nil {
		return fmt.Errorf("[add_task]: %w", err)
	}
	return nil
}

// Set as completed a task \
// Return an error if the id is invalid
func CompleteTask(id int) error {
	file, err := openFile(os.O_RDWR)
	if err != nil {
		return fmt.Errorf("[complete_task]: %w", err)
	}
	tasks, err := readTasks(file)
	if err != nil {
		return fmt.Errorf("[complete_task]: %w", err)
	}
	ret := fmt.Errorf("[complete_task]: %w %d", ErrOutOfBounds, id)
	for idx := range len(tasks) {
		if tasks[idx].ID != id {
			continue
		}

		tasks[idx].IsCompleted = true
		ret = nil
		break
	}
	if ret != nil {
		return ret
	}
	if err := writeTasks(file, tasks); err != nil {
		return fmt.Errorf("[complete_task]: %w", err)
	}
	return nil
}

// Remove a task from the list \
// Return an error if the id is invalid
func RemoveTask(id int) error {
	file, err := openFile(os.O_RDWR)
	if err != nil {
		return fmt.Errorf("[remove_task]: %w", err)
	}
	tasks, err := readTasks(file)
	if err != nil {
		return fmt.Errorf("[remove_task]: %w", err)
	}
	ret := fmt.Errorf("[remove_task]: %w %d", ErrOutOfBounds, id)
	var outputTasks []Task
	for idx := range len(tasks) {
		if tasks[idx].ID != id {
			outputTasks = append(outputTasks, tasks[idx])
			continue
		}

		ret = nil
	}
	if ret != nil {
		return ret
	}
	if err := writeTasks(file, outputTasks); err != nil {
		return fmt.Errorf("[remove_task]: %w", err)
	}
	return nil
}
