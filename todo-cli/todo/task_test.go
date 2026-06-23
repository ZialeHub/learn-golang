package todo

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestListTasks(t *testing.T) {
	t.Setenv("TASKS_DB", filepath.Join(t.TempDir(), "tasks.json"))
	if err := ListTasks(); err != nil {
		t.Fatalf("got %v, expected %v", err, nil)
	}
}

func TestAddTasks(t *testing.T) {
	tests := []struct {
		testName  string
		taskName  string
		taskDesc  string
		wantError error
	}{
		{"valid task", "Read 10 pages", "Read at least 10 pages of a book", nil},
		{"empty name", "    	", "Workout for 30 minutes", ErrNameEmptyValue},
		{"empty description", "Buy new shoes", "   	 ", ErrDescEmptyValue},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			t.Setenv("TASKS_DB", filepath.Join(t.TempDir(), "tasks.json"))
			if err := AddTask(test.taskName, test.taskDesc); !errors.Is(err, test.wantError) {
				t.Fatalf("got %v, expected %v", err, test.wantError)
			}
		})
	}
}

func TestCompleteTasks(t *testing.T) {
	tests := []struct {
		testName  string
		ID        int
		wantError error
	}{
		{"valid ID", 0, nil},
		{"ID out of bounds", 99, ErrOutOfBounds},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			t.Setenv("TASKS_DB", filepath.Join(t.TempDir(), "tasks.json"))
			_ = AddTask("testTask", "testTaskDesc")
			if err := CompleteTask(test.ID); !errors.Is(err, test.wantError) {
				t.Fatalf("got %v, expected %v", err, test.wantError)
			}
		})
	}
}

func TestCompleteTask_Persistence(t *testing.T) {
	t.Setenv("TASKS_DB", filepath.Join(t.TempDir(), "tasks.json"))
	_ = AddTask("testTask", "testTaskDesc")
	if err := CompleteTask(0); err != nil {
		t.Fatalf("TestCompleteTask_Persistence: %v", err)
	}

	file, err := openFile(os.O_RDONLY)
	if err != nil {
		t.Fatalf("TestCompleteTask_Persistence: %v", err)
	}
	defer func() { _ = file.Close() }()
	tasks, err := readTasks(file)
	if err != nil {
		t.Fatalf("TestCompleteTask_Persistence: %v", err)
	}
	if !tasks[0].IsCompleted {
		t.Fatalf("expected task to be marked completed")
	}
}

func TestRemoveTasks(t *testing.T) {
	tests := []struct {
		testName  string
		ID        int
		wantError error
	}{
		{"valid ID", 0, nil},
		{"ID out of bounds", 99, ErrOutOfBounds},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			t.Setenv("TASKS_DB", filepath.Join(t.TempDir(), "tasks.json"))
			_ = AddTask("testTask", "testTaskDesc")
			if err := RemoveTask(test.ID); !errors.Is(err, test.wantError) {
				t.Fatalf("got %v, expected %v", err, test.wantError)
			}
		})
	}
}

func TestRemoveTask_Persistence(t *testing.T) {
	t.Setenv("TASKS_DB", filepath.Join(t.TempDir(), "tasks.json"))
	_ = AddTask("testTask", "testTaskDesc")
	if err := RemoveTask(0); err != nil {
		t.Fatalf("TestRemoveTask_Persistence: %v", err)
	}

	file, err := openFile(os.O_RDONLY)
	if err != nil {
		t.Fatalf("TestRemoveTask_Persistence: %v", err)
	}
	defer func() { _ = file.Close() }()
	tasks, err := readTasks(file)
	if err != nil {
		t.Fatalf("TestRemoveTask_Persistence: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected task to be removed")
	}
}
