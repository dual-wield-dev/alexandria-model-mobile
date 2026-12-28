package notes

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
	maxTitle   = 200
	maxContent = 20000
	maxTags    = 20
	maxTag     = 40
)

// ErrValidation is returned when a note payload fails domain rules.
var ErrValidation = errors.New("invalid note")

// Input is the create/update payload accepted from HTTP or tests.
type Input struct {
	ClientID string   `json:"client_id"`
	Title    string   `json:"title"`
	Content  string   `json:"content"`
	Pinned   *bool    `json:"pinned"`
	Tags     []string `json:"tags"`
}

// Service applies note domain rules on top of store.NoteStore.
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

// List returns the caller's notes.
func (s *Service) List(ctx context.Context, userID string) ([]store.Note, error) {
	items, err := s.Store.ListNotes(ctx, userID)
	if err != nil {
		s.Log.Error().Err(err).Str("user_id", userID).Msg("list notes")
		return nil, err
	}
	return items, nil
}

// Get returns one note owned by the caller.
func (s *Service) Get(ctx context.Context, userID, id string) (store.Note, error) {
	note, err := s.Store.GetNote(ctx, userID, id)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			s.Log.Error().Err(err).Str("note_id", id).Msg("get note")
		}
		return store.Note{}, err
	}
	return note, nil
}

// Create inserts a note. Duplicate ClientID returns the existing row.
func (s *Service) Create(ctx context.Context, userID string, in Input) (store.Note, bool, error) {
	if err := validateCreate(in); err != nil {
		return store.Note{}, false, err
	}
	if existing, err := s.Store.GetNoteByClientID(ctx, userID, in.ClientID); err == nil {
		return existing, false, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		s.Log.Error().Err(err).Msg("lookup note client_id")
		return store.Note{}, false, err
	}
	now := s.now()
	pinned := false
	if in.Pinned != nil {
		pinned = *in.Pinned
	}
	note := store.Note{
		ID:        ids.New(),
		UserID:    userID,
		ClientID:  in.ClientID,
		Title:     strings.TrimSpace(in.Title),
		Content:   in.Content,
		Pinned:    pinned,
		Tags:      cleanTags(in.Tags),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.Store.CreateNote(ctx, note); err != nil {
		s.Log.Error().Err(err).Msg("create note")
		return store.Note{}, false, err
	}
	return note, true, nil
}

// Update patches mutable fields on an existing note.
func (s *Service) Update(ctx context.Context, userID, id string, in Input) (store.Note, error) {
	note, err := s.Get(ctx, userID, id)
	if err != nil {
		return store.Note{}, err
	}
	if strings.TrimSpace(in.Title) != "" {
		note.Title = strings.TrimSpace(in.Title)
	}
	if in.Content != "" {
		if utf8.RuneCountInString(in.Content) > maxContent {
			return store.Note{}, fmt.Errorf("%w: content too long", ErrValidation)
		}
		note.Content = in.Content
	}
	if in.Pinned != nil {
		note.Pinned = *in.Pinned
	}
	if in.Tags != nil {
		note.Tags = cleanTags(in.Tags)
	}
	if utf8.RuneCountInString(note.Title) == 0 || utf8.RuneCountInString(note.Title) > maxTitle {
		return store.Note{}, fmt.Errorf("%w: title", ErrValidation)
	}
	note.UpdatedAt = s.now()
	if err := s.Store.UpdateNote(ctx, note); err != nil {
		s.Log.Error().Err(err).Str("note_id", id).Msg("update note")
		return store.Note{}, err
	}
	return note, nil
}

// Delete removes a note owned by the caller.
func (s *Service) Delete(ctx context.Context, userID, id string) error {
	if err := s.Store.DeleteNote(ctx, userID, id); err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			s.Log.Error().Err(err).Str("note_id", id).Msg("delete note")
		}
		return err
	}
	return nil
}

func validateCreate(in Input) error {
	if strings.TrimSpace(in.ClientID) == "" {
		return fmt.Errorf("%w: client_id required", ErrValidation)
	}
	title := strings.TrimSpace(in.Title)
	if title == "" || utf8.RuneCountInString(title) > maxTitle {
		return fmt.Errorf("%w: title", ErrValidation)
	}
	if utf8.RuneCountInString(in.Content) > maxContent {
		return fmt.Errorf("%w: content too long", ErrValidation)
	}
	if len(in.Tags) > maxTags {
		return fmt.Errorf("%w: too many tags", ErrValidation)
	}
	return nil
}

func cleanTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seen := map[string]struct{}{}
	for _, tag := range tags {
		t := strings.TrimSpace(tag)
		if t == "" || utf8.RuneCountInString(t) > maxTag {
			continue
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
		if len(out) >= maxTags {
			break
		}
	}
	return out
}
