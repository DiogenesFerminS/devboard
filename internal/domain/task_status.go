// Package domain centralized all domain logic
package domain

import (
	"encoding/json"
	"fmt"
)

// TaskStatus its a custom type for manage all task status logic
type TaskStatus string

const (
	// TaskStatusTodo represents a todo when is recently added to the todo list
	TaskStatusTodo TaskStatus = "todo"
	// TaskStatusInProgress represents a todo when its in progress
	TaskStatusInProgress TaskStatus = "in_progress"
	// TaskStatusDone represents a todo when is completed
	TaskStatusDone TaskStatus = "done"
)

// IsValid it's a method that we can use to validate a unknow status that we receive from http request
func (taskStatus TaskStatus) IsValid() bool {
	switch taskStatus {
	case TaskStatusTodo, TaskStatusInProgress, TaskStatusDone:
		return true
	default:
		return false
	}
}

// UnmarshalJSON allow us convert raw data to domain data structs
func (taskStatus *TaskStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	status := TaskStatus(raw)

	if !status.IsValid() {
		return fmt.Errorf("invalid task status: %s", status)
	}

	*taskStatus = status
	return nil
}
