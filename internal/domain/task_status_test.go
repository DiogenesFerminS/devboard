package domain

import (
	"encoding/json"
	"testing"
)

type CreateTaskRequest struct {
	Title  string     `json:"title"`
	Status TaskStatus `json:"status"`
}

func TestCreateTaskRequestValid(t *testing.T) {
	body := []byte(`{"title": "Test Task", "status": "todo"}`)

	var req CreateTaskRequest

	err := json.Unmarshal(body, &req)

	if err != nil {
		t.Fatalf("No se esperaba error al parsear la req, se recibio %s", err)
	}

	if req.Status != TaskStatusTodo {
		t.Fatalf("Se esperaba que status = todo, se recibio %s", req.Status)
	}
}

func TestCreateTaskRequestInvalid(t *testing.T) {
	body := []byte(`{"title": "Test Task", "status": "invalid_status"}`)

	var req CreateTaskRequest

	err := json.Unmarshal(body, &req)

	if err == nil {
		t.Fatalf("Se esperaba error al parsear la req")
	}

	expectedError := "invalid task status: invalid_status"

	if err.Error() != expectedError {
		t.Fatalf("Se esperaba error '%s', se recibio '%s'", expectedError, err.Error())
	}
}
