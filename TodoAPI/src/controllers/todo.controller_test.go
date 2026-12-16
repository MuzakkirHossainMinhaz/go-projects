package controllers

import "testing"

func TestValidateTodoRequest(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		description string
		wantErr     bool
	}{
		{name: "valid", title: "Buy groceries", description: "Milk and bread", wantErr: false},
		{name: "missing title", title: "   ", description: "Details", wantErr: true},
		{name: "title too long", title: string(make([]byte, 201)), wantErr: true},
		{name: "description too long", title: "Task", description: string(make([]byte, 1001)), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, description, err := validateTodoRequest(tt.title, tt.description)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateTodoRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil {
				if title != tt.title && title != "Task" {
					t.Fatalf("validateTodoRequest() title = %q", title)
				}
				if description != tt.description {
					t.Fatalf("validateTodoRequest() description = %q", description)
				}
			}
		})
	}
}
