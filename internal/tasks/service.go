package tasks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/ids"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
	"github.com/rs/zerolog"
)

const (
	maxTitle = 200
	maxBody  = 8000
	maxTags  = 20
	maxTag   = 40
)

// ErrValidation is returned when a task payload fails domain rules.
var ErrValidation = errors.New("invalid task")

// Input is the create/update payload accepted from HTTP or tests.
type Input struct {
	ClientID  string   `json:"client_id"`
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Completed *bool    `json:"completed"`
	Priority  string   `json:"priority"`
	DueDate   *string  `json:"due_date"`
	Tags      []string `json:"tags"`
}

// Service applies task domain rules on top of store.TaskStore.
type Service struct {
	Store store.Store
	Log   zerolog.Logger
	Now   func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// List returns the caller's tasks.
func (s *Service) List(ctx context.Context, userID string) ([]store.Task, error) {
	items, err := s.Store.ListTasks(ctx, userID)
	if err != nil {
		s.Log.Error().Err(err).Str("user_id", userID).Msg("list tasks")
		return nil, err
	}
	return items, nil
}

// Get returns one task owned by the caller.
func (s *Service) Get(ctx context.Context, userID, id string) (store.Task, error) {
	task, err := s.Store.GetTask(ctx, userID, id)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			s.Log.Error().Err(err).Str("task_id", id).Msg("get task")
		}
		return store.Task{}, err
	}
	return task, nil
}

// Create inserts a task. If ClientID already exists for the user, the existing
// row is returned so offline retries stay idempotent.
func (s *Service) Create(ctx context.Context, userID string, in Input) (store.Task, bool, error) {
	if err := validateCreate(in); err != nil {
		return store.Task{}, false, err
	}
	if existing, err := s.Store.GetTaskByClientID(ctx, userID, in.ClientID); err == nil {
		return existing, false, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		s.Log.Error().Err(err).Msg("lookup task client_id")
		return store.Task{}, false, err
	}
	now := s.now()
	completed := false
	if in.Completed != nil {
		completed = *in.Completed
	}
	priority := in.Priority
	if priority == "" {
		priority = store.PriorityMedium
	}
	task := store.Task{
		ID:        ids.New(),
		UserID:    userID,
		ClientID:  in.ClientID,
		Title:     strings.TrimSpace(in.Title),
		Body:      in.Body,
		Completed: completed,
		Priority:  priority,
		DueDate:   normalizeDue(in.DueDate),
		Tags:      cleanTags(in.Tags),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.Store.CreateTask(ctx, task); err != nil {
		s.Log.Error().Err(err).Msg("create task")
		return store.Task{}, false, err
	}
	return task, true, nil
}

// Update patches mutable fields on an existing task.
func (s *Service) Update(ctx context.Context, userID, id string, in Input) (store.Task, error) {
	task, err := s.Get(ctx, userID, id)
	if err != nil {
		return store.Task{}, err
	}
	if strings.TrimSpace(in.Title) != "" {
		task.Title = strings.TrimSpace(in.Title)
	}
	if in.Body != "" || in.Title != "" {
		if utf8.RuneCountInString(in.Body) > maxBody {
			return store.Task{}, fmt.Errorf("%w: body too long", ErrValidation)
		}
		if in.Body != "" {
			task.Body = in.Body
		}
	}
	if in.Completed != nil {
		task.Completed = *in.Completed
	}
	if in.Priority != "" {
		if !store.ValidPriority(in.Priority) {
			return store.Task{}, fmt.Errorf("%w: priority", ErrValidation)
		}
		task.Priority = in.Priority
	}
	if in.DueDate != nil {
		task.DueDate = normalizeDue(in.DueDate)
	}
	if in.Tags != nil {
		task.Tags = cleanTags(in.Tags)
	}
	if utf8.RuneCountInString(task.Title) == 0 || utf8.RuneCountInString(task.Title) > maxTitle {
		return store.Task{}, fmt.Errorf("%w: title", ErrValidation)
	}
	task.UpdatedAt = s.now()
	if err := s.Store.UpdateTask(ctx, task); err != nil {
		s.Log.Error().Err(err).Str("task_id", id).Msg("update task")
		return store.Task{}, err
	}
	return task, nil
}

// Delete removes a task owned by the caller.
func (s *Service) Delete(ctx context.Context, userID, id string) error {
	if err := s.Store.DeleteTask(ctx, userID, id); err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			s.Log.Error().Err(err).Str("task_id", id).Msg("delete task")
		}
		return err
	}
	return nil
}
