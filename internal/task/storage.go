package task

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/SachinDas246/pit/pkg/fileutil"
)

// TaskList represents a list of tasks for a project
type TaskList struct {
	Tasks []*Task `json:"tasks"`
}

// LoadTasks loads all tasks for a project
func LoadTasks(projectName string) ([]*Task, error) {
	tasksDir, err := fileutil.GetTasksDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks directory: %w", err)
	}

	filePath := filepath.Join(tasksDir, projectName+".json")
	if !fileutil.FileExists(filePath) {
		return []*Task{}, nil
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read tasks file: %w", err)
	}

	var taskList TaskList
	if err := json.Unmarshal(data, &taskList); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tasks: %w", err)
	}

	return taskList.Tasks, nil
}

// SaveTasks saves all tasks for a project
func SaveTasks(projectName string, tasks []*Task) error {
	tasksDir, err := fileutil.GetTasksDir()
	if err != nil {
		return fmt.Errorf("failed to get tasks directory: %w", err)
	}

	if err := fileutil.EnsureDir(tasksDir); err != nil {
		return fmt.Errorf("failed to create tasks directory: %w", err)
	}

	taskList := TaskList{Tasks: tasks}
	data, err := json.MarshalIndent(taskList, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal tasks: %w", err)
	}

	filePath := filepath.Join(tasksDir, projectName+".json")
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write tasks file: %w", err)
	}

	return nil
}

// AddTask adds a new task to a project
func AddTask(projectName string, task *Task) error {
	tasks, err := LoadTasks(projectName)
	if err != nil {
		return err
	}

	tasks = append(tasks, task)
	return SaveTasks(projectName, tasks)
}

// UpdateTask updates an existing task
func UpdateTask(projectName string, updatedTask *Task) error {
	tasks, err := LoadTasks(projectName)
	if err != nil {
		return err
	}

	found := false
	for i, task := range tasks {
		if task.ID == updatedTask.ID {
			tasks[i] = updatedTask
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("task with ID '%s' not found", updatedTask.ID)
	}

	return SaveTasks(projectName, tasks)
}

// DeleteTask removes a task from a project
func DeleteTask(projectName, taskID string) error {
	tasks, err := LoadTasks(projectName)
	if err != nil {
		return err
	}

	newTasks := make([]*Task, 0, len(tasks))
	found := false
	for _, task := range tasks {
		if task.ID == taskID {
			found = true
			continue
		}
		newTasks = append(newTasks, task)
	}

	if !found {
		return fmt.Errorf("task with ID '%s' not found", taskID)
	}

	return SaveTasks(projectName, newTasks)
}

// FindTaskByID finds a task by its ID
func FindTaskByID(projectName, taskID string) (*Task, error) {
	tasks, err := LoadTasks(projectName)
	if err != nil {
		return nil, err
	}

	for _, task := range tasks {
		if task.ID == taskID {
			return task, nil
		}
	}

	return nil, fmt.Errorf("task with ID '%s' not found", taskID)
}
