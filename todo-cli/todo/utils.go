package todo

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func openFile(flag int) (*os.File, error) {
	file, err := os.OpenFile(dbPath(), flag, 0644)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrOpenFile, err)
	}
	return file, nil
}

func readTasks(file *os.File) ([]Task, error) {
	buf, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrReadFile, err)
	}
	var tasks []Task
	if len(buf) != 0 {
		if err := json.Unmarshal(buf, &tasks); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrJSONFormat, err)
		}
	}
	return tasks, nil
}

func writeTasks(file *os.File, tasks []Task) (err error) {
	defer func() {
		if cerr := file.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	outBuf, err := json.Marshal(tasks)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrJSONFormat, err)
	}
	if err := file.Truncate(0); err != nil {
		return fmt.Errorf("%w: %w", ErrTruncateFile, err)
	}
	if _, err := file.WriteAt(outBuf, 0); err != nil {
		return fmt.Errorf("%w: %w", ErrWriteFile, err)
	}
	return nil
}
