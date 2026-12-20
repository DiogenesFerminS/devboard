package domain

import (
	"encoding/json"
	"fmt"
)

type TaskStatus string

const (
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusDone       TaskStatus = "done"
)

func (taskStatus TaskStatus) IsValid() bool {
	switch taskStatus {
	case TaskStatusTodo, TaskStatusInProgress, TaskStatusDone:
		return true
	default:
		return false
	}
}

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
