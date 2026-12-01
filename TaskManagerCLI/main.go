package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	minPriority = 1
	maxPriority = 5
	tasksFile   = "tasks.txt"
)

var errInvalidTaskID = errors.New("task ID must be a positive number")

type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
	Priority    int    `json:"priority"`
}

func (t Task) Describe() string {
	status := "Pending"
	if t.Completed {
		status = "Completed"
	}

	return fmt.Sprintf("Task ID: %d\nTitle: %s\nDescription: %s\nStatus: %s\nPriority: %d (%s)", t.ID, t.Title, t.Description, status, t.Priority, priorityName(t.Priority))
}

func (t Task) IsUrgent() bool {
	return t.Priority >= 3 && !t.Completed
}

func priorityName(priority int) string {
	switch priority {
	case 1:
		return "Low"
	case 2:
		return "Normal"
	case 3:
		return "High"
	case 4:
		return "Very high"
	case 5:
		return "Critical"
	default:
		return "Unknown"
	}
}

func loadTasks(path string) ([]Task, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading task data: %w", err)
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("decoding task data: %w", err)
	}
	if tasks == nil {
		tasks = []Task{}
	}
	if err := validateTasks(tasks); err != nil {
		return nil, fmt.Errorf("invalid task data: %w", err)
	}
	return tasks, nil
}

func saveTasks(path string, tasks []Task) error {
	if err := validateTasks(tasks); err != nil {
		return fmt.Errorf("validating tasks: %w", err)
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding tasks: %w", err)
	}
	data = append(data, '\n')

	tempFile, err := os.CreateTemp(filepath.Dir(path), ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temporary task data: %w", err)
	}
	defer os.Remove(tempFile.Name())

	if _, err := tempFile.Write(data); err != nil {
		tempFile.Close()
		return fmt.Errorf("writing temporary task data: %w", err)
	}
	if err := tempFile.Sync(); err != nil {
		tempFile.Close()
		return fmt.Errorf("syncing temporary task data: %w", err)
	}
	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("closing temporary task data: %w", err)
	}
	if err := os.Rename(tempFile.Name(), path); err != nil {
		return fmt.Errorf("writing task data: %w", err)
	}
	return nil
}

func validateTasks(tasks []Task) error {
	ids := make(map[int]struct{}, len(tasks))
	for _, task := range tasks {
		if task.ID < 1 {
			return fmt.Errorf("task ID %d must be positive", task.ID)
		}
		if _, exists := ids[task.ID]; exists {
			return fmt.Errorf("duplicate task ID %d", task.ID)
		}
		ids[task.ID] = struct{}{}
		if strings.TrimSpace(task.Title) == "" {
			return fmt.Errorf("task %d has an empty title", task.ID)
		}
		if task.Priority < minPriority || task.Priority > maxPriority {
			return fmt.Errorf("task %d has priority outside %d-%d", task.ID, minPriority, maxPriority)
		}
	}
	return nil
}

func findTaskIndex(tasks []Task, id int) (int, error) {
	for i, task := range tasks {
		if task.ID == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("no task found with ID %d", id)
}

func addTask(tasks []Task, newTask Task) []Task {
	return append(tasks, newTask)
}

func removeTask(tasks []Task, id int) ([]Task, error) {
	index, err := findTaskIndex(tasks, id)
	if err != nil {
		return tasks, err
	}
	return append(tasks[:index], tasks[index+1:]...), nil
}

func markTaskCompleted(tasks []Task, id int) ([]Task, error) {
	index, err := findTaskIndex(tasks, id)
	if err != nil {
		return tasks, err
	}
	tasks[index].Completed = true
	return tasks, nil
}

func readLine(reader *bufio.Reader, output io.Writer, prompt string) (string, error) {
	if _, err := io.WriteString(output, prompt); err != nil {
		return "", err
	}
	input, err := reader.ReadString('\n')
	if err != nil && !(errors.Is(err, io.EOF) && len(input) > 0) {
		return "", err
	}
	return strings.TrimSpace(input), nil
}

func printMenu(output io.Writer) {
	fmt.Fprintln(output, "\n----- Task Manager CLI -----")
	fmt.Fprintln(output, "1. Add Task")
	fmt.Fprintln(output, "2. Remove Task")
	fmt.Fprintln(output, "3. Mark Task as Completed")
	fmt.Fprintln(output, "4. List Tasks")
	fmt.Fprintln(output, "5. Exit")
}

func run(input io.Reader, output io.Writer) error {
	return runWithStore(input, output, tasksFile)
}

func runWithStore(input io.Reader, output io.Writer, storePath string) error {
	reader := bufio.NewReader(input)
	tasks, err := loadTasks(storePath)
	if err != nil {
		return fmt.Errorf("loading tasks from %s: %w", storePath, err)
	}
	nextID := 1
	for _, task := range tasks {
		if task.ID >= nextID {
			nextID = task.ID + 1
		}
	}

	for {
		printMenu(output)
		choice, err := readLine(reader, output, "Choose an option: ")
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading menu choice: %w", err)
		}

		switch choice {
		case "1":
			title, err := readLine(reader, output, "Enter task title: ")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("reading task title: %w", err)
			}
			if title == "" {
				fmt.Fprintln(output, "[ERROR] Task title cannot be empty.")
				continue
			}

			description, err := readLine(reader, output, "Enter task description: ")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("reading task description: %w", err)
			}

			priorityText, err := readLine(reader, output, "Enter task priority (1-5): ")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("reading task priority: %w", err)
			}
			priority, err := strconv.Atoi(priorityText)
			if err != nil || priority < minPriority || priority > maxPriority {
				fmt.Fprintf(output, "[ERROR] Priority must be a number between %d and %d.\n", minPriority, maxPriority)
				continue
			}

			task := Task{
				ID:          nextID,
				Title:       title,
				Description: description,
				Priority:    priority,
			}
			updatedTasks := addTask(append([]Task(nil), tasks...), task)
			if err := saveTasks(storePath, updatedTasks); err != nil {
				fmt.Fprintf(output, "[ERROR] Saving task: %v\n", err)
				continue
			}
			tasks = updatedTasks
			nextID++
			fmt.Fprintf(output, "Task added successfully! Task ID: %d\n", task.ID)

		case "2":
			id, err := promptTaskID(reader, output, "Enter task ID to remove: ")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if errors.Is(err, errInvalidTaskID) {
				fmt.Fprintf(output, "[ERROR] %v\n", err)
				continue
			}
			if err != nil {
				return fmt.Errorf("reading task ID: %w", err)
			}
			updatedTasks, err := removeTask(append([]Task(nil), tasks...), id)
			if err != nil {
				fmt.Fprintf(output, "[ERROR] %v\n", err)
				continue
			}
			if err := saveTasks(storePath, updatedTasks); err != nil {
				fmt.Fprintf(output, "[ERROR] Saving task changes: %v\n", err)
				continue
			}
			tasks = updatedTasks
			fmt.Fprintln(output, "Task removed successfully.")

		case "3":
			id, err := promptTaskID(reader, output, "Enter task ID to mark as completed: ")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if errors.Is(err, errInvalidTaskID) {
				fmt.Fprintf(output, "[ERROR] %v\n", err)
				continue
			}
			if err != nil {
				return fmt.Errorf("reading task ID: %w", err)
			}
			updatedTasks, err := markTaskCompleted(append([]Task(nil), tasks...), id)
			if err != nil {
				fmt.Fprintf(output, "[ERROR] %v\n", err)
				continue
			}
			if err := saveTasks(storePath, updatedTasks); err != nil {
				fmt.Fprintf(output, "[ERROR] Saving task changes: %v\n", err)
				continue
			}
			tasks = updatedTasks
			fmt.Fprintln(output, "Task marked as completed successfully.")

		case "4":
			fmt.Fprintln(output, "\n----- Tasks -----")
			if len(tasks) == 0 {
				fmt.Fprintln(output, "No tasks available.")
				continue
			}
			for i, task := range tasks {
				if i > 0 {
					fmt.Fprintln(output)
				}
				fmt.Fprintln(output, task.Describe())
				if task.IsUrgent() {
					fmt.Fprintln(output, "^ This task is urgent!")
				}
			}

		case "5":
			fmt.Fprintln(output, "Exiting...")
			return nil

		default:
			fmt.Fprintln(output, "Invalid option. Please choose an option from 1 to 5.")
		}
	}
}

func promptTaskID(reader *bufio.Reader, output io.Writer, prompt string) (int, error) {
	idText, err := readLine(reader, output, prompt)
	if err != nil {
		return 0, err
	}
	id, err := strconv.Atoi(idText)
	if err != nil || id < 1 {
		return 0, errInvalidTaskID
	}
	return id, nil
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
