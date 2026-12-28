package tasks

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

func validateCreate(in Input) error {
	if strings.TrimSpace(in.ClientID) == "" {
		return fmt.Errorf("%w: client_id required", ErrValidation)
	}
	title := strings.TrimSpace(in.Title)
	if title == "" || utf8.RuneCountInString(title) > maxTitle {
		return fmt.Errorf("%w: title", ErrValidation)
	}
	if utf8.RuneCountInString(in.Body) > maxBody {
		return fmt.Errorf("%w: body too long", ErrValidation)
	}
	if in.Priority != "" && !store.ValidPriority(in.Priority) {
		return fmt.Errorf("%w: priority", ErrValidation)
	}
	if in.DueDate != nil && *in.DueDate != "" {
		if _, err := time.Parse("2006-01-02", *in.DueDate); err != nil {
			return fmt.Errorf("%w: due_date", ErrValidation)
		}
	}
	if len(in.Tags) > maxTags {
		return fmt.Errorf("%w: too many tags", ErrValidation)
	}
	return nil
}

func normalizeDue(due *string) *string {
	if due == nil {
		return nil
	}
	v := strings.TrimSpace(*due)
	if v == "" {
		return nil
	}
	return &v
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
