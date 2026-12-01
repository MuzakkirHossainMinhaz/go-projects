package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTaskOperations(t *testing.T) {
	tasks := addTask(nil, Task{ID: 1, Title: "urgent", Priority: 4})
	tasks = addTask(tasks, Task{ID: 2, Title: "later", Priority: 1})

	if !tasks[0].IsUrgent() {
		t.Fatal("expected an incomplete high-priority task to be urgent")
	}
	if tasks[1].IsUrgent() {
		t.Fatal("expected a low-priority task not to be urgent")
	}

	var err error
	tasks, err = markTaskCompleted(tasks, 1)
	if err != nil {
		t.Fatalf("markTaskCompleted returned an error: %v", err)
	}
	if !tasks[0].Completed || tasks[0].IsUrgent() {
		t.Fatal("completed tasks should not be urgent")
	}

	tasks, err = removeTask(tasks, 2)
	if err != nil {
		t.Fatalf("removeTask returned an error: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != 1 {
		t.Fatalf("unexpected tasks after removal: %#v", tasks)
	}

	if _, err := removeTask(tasks, 99); err == nil {
		t.Fatal("expected removing an unknown task to return an error")
	}
	if _, err := markTaskCompleted(tasks, 99); err == nil {
		t.Fatal("expected completing an unknown task to return an error")
	}
}

func TestRunValidatesInputAndContinues(t *testing.T) {
	input := strings.NewReader(
		"1\n \n" + // Reject a blank title.
			"1\nBad priority\nDescription\n9\n" + // Reject an out-of-range priority.
			"1\nValid task\nDescription\n5\n" +
			"2\ninvalid\n" + // Reject an invalid ID and keep the CLI running.
			"2\n99\n" + // Report a missing task without claiming success.
			"3\n1\n" +
			"4\n" +
			"5\n",
	)
	var output strings.Builder

	if err := runWithStore(input, &output, filepath.Join(t.TempDir(), tasksFile)); err != nil {
		t.Fatalf("run returned an error: %v", err)
	}

	result := output.String()
	for _, expected := range []string{
		"Task title cannot be empty",
		"Priority must be a number between 1 and 5",
		"Task added successfully! Task ID: 1",
		"task ID must be a positive number",
		"no task found with ID 99",
		"Task marked as completed successfully.",
		"Title: Valid task",
		"Status: Completed",
		"Exiting...",
	} {
		if !strings.Contains(result, expected) {
			t.Errorf("output does not contain %q:\n%s", expected, result)
		}
	}
	if strings.Contains(result, "Task removed successfully.") {
		t.Fatal("failed removal must not report success")
	}
	if strings.Contains(result, "^ This task is urgent!") {
		t.Fatal("completed tasks must not be listed as urgent")
	}
}

func TestRunAcceptsInputWithoutTrailingNewline(t *testing.T) {
	var output strings.Builder
	if err := runWithStore(strings.NewReader("1\nTask\nDescription\n3"), &output, filepath.Join(t.TempDir(), tasksFile)); err != nil {
		t.Fatalf("run returned an error at EOF: %v", err)
	}
	if !strings.Contains(output.String(), "Task added successfully! Task ID: 1") {
		t.Fatalf("expected final line to be accepted:\n%s", output.String())
	}
}

func TestTasksPersistAcrossRuns(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), tasksFile)
	var firstOutput strings.Builder
	if err := runWithStore(strings.NewReader("1\nSaved task\nKeep this description\n4\n5\n"), &firstOutput, storePath); err != nil {
		t.Fatalf("first run returned an error: %v", err)
	}

	var secondOutput strings.Builder
	if err := runWithStore(strings.NewReader("3\n1\n4\n5\n"), &secondOutput, storePath); err != nil {
		t.Fatalf("second run returned an error: %v", err)
	}
	for _, expected := range []string{"Title: Saved task", "Description: Keep this description", "Priority: 4 (Very high)"} {
		if !strings.Contains(secondOutput.String(), expected) {
			t.Errorf("second run output does not contain %q:\n%s", expected, secondOutput.String())
		}
	}
	if !strings.Contains(secondOutput.String(), "Status: Completed") {
		t.Fatalf("completion was not reflected in the task listing:\n%s", secondOutput.String())
	}

	tasks, err := loadTasks(storePath)
	if err != nil {
		t.Fatalf("loadTasks returned an error: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != 1 || !tasks[0].Completed {
		t.Fatalf("unexpected saved tasks: %#v", tasks)
	}

	var thirdOutput strings.Builder
	if err := runWithStore(strings.NewReader("2\n1\n4\n5\n"), &thirdOutput, storePath); err != nil {
		t.Fatalf("third run returned an error: %v", err)
	}
	if !strings.Contains(thirdOutput.String(), "No tasks available.") {
		t.Fatalf("removed task was not removed from persistent storage:\n%s", thirdOutput.String())
	}
}

func TestLoadTasksRejectsInvalidData(t *testing.T) {
	path := filepath.Join(t.TempDir(), tasksFile)
	if err := os.WriteFile(path, []byte(`[{"id":1,"title":"Task","priority":9}]`), 0600); err != nil {
		t.Fatalf("writing invalid test data: %v", err)
	}
	if _, err := loadTasks(path); err == nil {
		t.Fatal("expected invalid persisted task data to return an error")
	}
}

func TestPriorityNames(t *testing.T) {
	names := []string{"Low", "Normal", "High", "Very high", "Critical"}
	for priority, expected := range names {
		if actual := priorityName(priority + 1); actual != expected {
			t.Errorf("priorityName(%d) = %q, want %q", priority+1, actual, expected)
		}
	}
}
