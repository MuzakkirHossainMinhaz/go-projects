package store

import (
	"sync"
	"testing"

	"TasksAPI/internal/models"
)

func TestTaskStoreCRUD(t *testing.T) {
	store := CreateTaskStore()
	created := store.Create(models.Task{Title: "write tests"})
	if created.ID == "" {
		t.Fatal("Create returned an empty ID")
	}

	got, err := store.Get(created.ID)
	if err != nil {
		t.Fatalf("Get(%q) returned an error: %v", created.ID, err)
	}
	if got != created {
		t.Fatalf("Get(%q) = %#v, want %#v", created.ID, got, created)
	}

	updated, err := store.Update(created.ID, models.Task{Title: "write regression tests", Done: true})
	if err != nil {
		t.Fatalf("Update(%q) returned an error: %v", created.ID, err)
	}
	if updated.ID != created.ID || updated.Title != "write regression tests" || !updated.Done {
		t.Fatalf("Update returned %#v, want updated task with ID %q", updated, created.ID)
	}

	if err := store.Delete(created.ID); err != nil {
		t.Fatalf("Delete(%q) returned an error: %v", created.ID, err)
	}
	if _, err := store.Get(created.ID); err != ErrorNotFound {
		t.Fatalf("Get(%q) after delete error = %v, want %v", created.ID, err, ErrorNotFound)
	}
}

func TestTaskStoreUpdateStatus(t *testing.T) {
	store := CreateTaskStore()
	created := store.Create(models.Task{Title: "preserve title"})

	for _, wantDone := range []bool{true, false} {
		if err := store.UpdateStatus(created.ID); err != nil {
			t.Fatalf("UpdateStatus(%q) returned an error: %v", created.ID, err)
		}

		got, err := store.Get(created.ID)
		if err != nil {
			t.Fatalf("Get(%q) returned an error: %v", created.ID, err)
		}
		if got.ID != created.ID || got.Title != created.Title || got.Done != wantDone {
			t.Fatalf("UpdateStatus stored %#v, want ID %q, title %q, Done %t", got, created.ID, created.Title, wantDone)
		}
	}
}

func TestTaskStoreUpdatePreservesID(t *testing.T) {
	tests := []struct {
		name   string
		bodyID string
	}{
		{name: "omitted ID"},
		{name: "conflicting ID", bodyID: "different-id"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := CreateTaskStore()
			created := store.Create(models.Task{Title: "original"})

			updated, err := store.Update(created.ID, models.Task{ID: test.bodyID, Title: "updated"})
			if err != nil {
				t.Fatalf("Update(%q) returned an error: %v", created.ID, err)
			}
			if updated.ID != created.ID {
				t.Fatalf("Update returned ID %q, want original ID %q", updated.ID, created.ID)
			}

			got, err := store.Get(created.ID)
			if err != nil {
				t.Fatalf("Get(%q) returned an error: %v", created.ID, err)
			}
			if got.ID != created.ID || got.Title != "updated" {
				t.Fatalf("stored task = %#v, want updated task with original ID %q", got, created.ID)
			}
			if test.bodyID != "" && got.ID == test.bodyID {
				t.Fatalf("update changed task identity to request ID %q", test.bodyID)
			}
		})
	}
}

func TestTaskStoreMissingTask(t *testing.T) {
	store := CreateTaskStore()
	if _, err := store.Get("missing"); err != ErrorNotFound {
		t.Errorf("Get missing task error = %v, want %v", err, ErrorNotFound)
	}
	if _, err := store.Update("missing", models.Task{}); err != ErrorNotFound {
		t.Errorf("Update missing task error = %v, want %v", err, ErrorNotFound)
	}
	if err := store.Delete("missing"); err != ErrorNotFound {
		t.Errorf("Delete missing task error = %v, want %v", err, ErrorNotFound)
	}
	if err := store.UpdateStatus("missing"); err != ErrorNotFound {
		t.Errorf("UpdateStatus missing task error = %v, want %v", err, ErrorNotFound)
	}
	if tasks := store.All(); len(tasks) != 0 {
		t.Errorf("store contains %d tasks after missing status update, want 0", len(tasks))
	}
}

func TestTaskStoreConcurrentAccess(t *testing.T) {
	store := CreateTaskStore()
	const workers = 32

	var wait sync.WaitGroup
	errs := make(chan error, workers)
	for range workers {
		wait.Add(1)
		go func() {
			defer wait.Done()

			created := store.Create(models.Task{Title: "concurrent"})
			if _, err := store.Get(created.ID); err != nil {
				errs <- err
				return
			}
			if _, err := store.Update(created.ID, models.Task{Title: "updated"}); err != nil {
				errs <- err
				return
			}
			_ = store.All()
			if err := store.Delete(created.ID); err != nil {
				errs <- err
			}
		}()
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent store operation returned an error: %v", err)
	}
	if tasks := store.All(); len(tasks) != 0 {
		t.Errorf("store contains %d tasks after concurrent create/delete operations, want 0", len(tasks))
	}
}
