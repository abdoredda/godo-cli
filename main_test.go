package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDeleteTask(t *testing.T) {
	tests := []struct {
		id             int
		tasks          []Task
		expectedErr    error
		expectedOutput []Task
		name           string
	}{
		{
			name:           "delete existing task",
			id:             1,
			tasks:          []Task{{ID: 1, Title: "test", Done: false}},
			expectedErr:    nil,
			expectedOutput: []Task{},
		},
		{
			name:           "delete un exist task",
			id:             15,
			tasks:          []Task{{ID: 2, Title: "test", Done: false}},
			expectedErr:    ErrTaskNotFound,
			expectedOutput: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := deleteTask(tt.id, tt.tasks)

			/*
				When you call `fmt.Errorf("task not found")` twice, Go allocates two separate structs in memory. They look identical but they're different pointers — like doing `new Exception("same")` twice in PHP and comparing with `===`. Same message, different objects, so `==` returns false. That's why sentinel errors work — `ErrTaskNotFound` is allocated **once** at package level. Every time you return it, you're returning the same pointer. So `errors.Is` has something stable to compare against.
			*/
			if tt.expectedErr != err {
				t.Errorf("expected error = %v but received = %v", tt.expectedErr, err)
			}

			if !reflect.DeepEqual(tt.expectedOutput, result) {
				t.Errorf("expected result = %v but received = %v", tt.expectedOutput, result)
			}
		})
	}
}

// os.CreateTemp, t.TempDir()
func TestLoadTasks(t *testing.T) {
	taskEx := []Task{{ID: 1, Title: "Tasks 1", Done: true}}
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(path, []byte(`[{"ID":1,"Title":"Tasks 1","Done":true}]`), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		filename       string
		setupFile      bool
		expectedError  bool
		expectedOutput []Task
		content        []byte
		name           string
	}{
		{
			"notExistFile",
			false,
			false,
			[]Task{},
			[]byte(`[{"ID":1,"Title":"Tasks 1","Done":true}]`),
			"it return error if file not exist",
		},
		{
			path,
			true,
			false,
			taskEx,
			[]byte(`[{"ID":1,"Title":"Tasks 1","Done":true}]`),
			"it return tasks if File exists and valid JSON",
		},
		{
			path,
			true,
			true,
			nil,
			[]byte(`not valid json`),
			"it return error if file exist but invalid json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupFile {
				writeErr := os.WriteFile(tt.filename, tt.content, 0644)
				if writeErr != nil {
					t.Fatal("can not read file:", tt.filename)
				}
			}

			tasks, err := loadTasks(tt.filename)
			if !reflect.DeepEqual(tt.expectedOutput, tasks) {
				t.Errorf("expected %v but received %v", tt.expectedOutput, tasks)
			}

			if tt.expectedError && err == nil {
				t.Error("invalid json")
			}
		})
	}
}

func TestStatusToggle(t *testing.T) {

	task := []Task{{ID: 1, Title: "Tasks 1", Done: true}}

	tests := []struct {
		taskId         int
		expectedErr    error
		expectedOutput []Task
		name           string
	}{
		{
			1,
			nil,
			[]Task{{ID: 1, Title: "Tasks 1", Done: false}},
			"it toggle Done correctly",
		},
		{
			122,
			ErrTaskNotFound,
			nil,
			"it return error if the task not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tasks, err := statusToggle(tt.taskId, task)
			if !reflect.DeepEqual(tasks, tt.expectedOutput) {
				t.Errorf("expected output %v but received %v", tt.expectedOutput, tasks)
			}

			if err != tt.expectedErr {
				t.Errorf("expected error %v but received %v", tt.expectedOutput, tasks)
			}
		})
	}
}
