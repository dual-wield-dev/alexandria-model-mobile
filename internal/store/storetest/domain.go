package storetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

func testTasks(t *testing.T, s store.Store) {
	t.Helper()
	ctx := context.Background()
	u := mustUser(t, s, "tasks@example.com")
	now := time.Now().UTC().Truncate(time.Millisecond)
	due := "2026-12-31"
	task := store.Task{
		ID:        "task-1-" + u.ID,
		UserID:    u.ID,
		ClientID:  "client-task-1",
		Title:     "Ship docs",
		Body:      "Write architecture.md",
		Completed: false,
		Priority:  store.PriorityHigh,
		DueDate:   &due,
		Tags:      []string{"docs", "amm"},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.CreateTask(ctx, task); err != nil {
		t.Fatalf("create task: %v", err)
	}
	got, err := s.GetTaskByClientID(ctx, u.ID, task.ClientID)
	if err != nil {
		t.Fatalf("get by client_id: %v", err)
	}
	if got.Title != task.Title || len(got.Tags) != 2 {
		t.Fatalf("task = %+v", got)
	}
	got.Completed = true
	got.UpdatedAt = now.Add(time.Minute)
	if err := s.UpdateTask(ctx, got); err != nil {
		t.Fatalf("update task: %v", err)
	}
	list, err := s.ListTasks(ctx, u.ID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(list) != 1 || !list[0].Completed {
		t.Fatalf("list = %+v", list)
	}
	if err := s.DeleteTask(ctx, u.ID, task.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	_, err = s.GetTask(ctx, u.ID, task.ID)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("deleted task err = %v", err)
	}
}

func testNotes(t *testing.T, s store.Store) {
	t.Helper()
	ctx := context.Background()
	u := mustUser(t, s, "notes@example.com")
	now := time.Now().UTC().Truncate(time.Millisecond)
	note := store.Note{
		ID:        "note-1-" + u.ID,
		UserID:    u.ID,
		ClientID:  "client-note-1",
		Title:     "Ideas",
		Content:   "Offline outbox",
		Pinned:    true,
		Tags:      []string{"pwa"},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.CreateNote(ctx, note); err != nil {
		t.Fatalf("create note: %v", err)
	}
	got, err := s.GetNoteByClientID(ctx, u.ID, note.ClientID)
	if err != nil {
		t.Fatalf("get note client_id: %v", err)
	}
	if !got.Pinned || got.Content != note.Content {
		t.Fatalf("note = %+v", got)
	}
	got.Pinned = false
	got.UpdatedAt = now.Add(time.Minute)
	if err := s.UpdateNote(ctx, got); err != nil {
		t.Fatalf("update note: %v", err)
	}
	list, err := s.ListNotes(ctx, u.ID)
	if err != nil {
		t.Fatalf("list notes: %v", err)
	}
	if len(list) != 1 || list[0].Pinned {
		t.Fatalf("list = %+v", list)
	}
	if err := s.DeleteNote(ctx, u.ID, note.ID); err != nil {
		t.Fatalf("delete note: %v", err)
	}
}
