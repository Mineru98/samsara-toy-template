package column_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

func TestNewColumn(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	boardID := board.NewID()

	t.Run("creates column with valid fields", func(t *testing.T) {
		col, err := column.New("", boardID, "  To Do  ", 0, now)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if col.ID == "" || col.BoardID != boardID || col.Title != "To Do" || col.Position != 0 {
			t.Fatalf("unexpected column: %+v", col)
		}
	})

	t.Run("rejects empty board id", func(t *testing.T) {
		_, err := column.New("", "", "To Do", 0, now)
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("rejects negative position", func(t *testing.T) {
		_, err := column.New("", boardID, "To Do", -1, now)
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("rejects blank or oversized title", func(t *testing.T) {
		if _, err := column.New("", boardID, " ", 0, now); !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation for blank title, got %v", err)
		}
		longTitle := strings.Repeat("x", column.MaxTitleLength+1)
		if _, err := column.New("", boardID, longTitle, 0, now); !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation for long title, got %v", err)
		}
	})
}

func TestColumnUpdate(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	col, err := column.New("", board.NewID(), "To Do", 0, now)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	if err := col.Update(nil, nil, now.Add(time.Second)); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation on empty update, got %v", err)
	}

	neg := -2
	if err := col.Update(nil, &neg, now.Add(time.Second)); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation on negative position, got %v", err)
	}

	nextTitle := "In Review"
	nextPos := 2
	if err := col.Update(&nextTitle, &nextPos, now.Add(time.Second)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col.Title != "In Review" || col.Position != 2 {
		t.Fatalf("unexpected updated column: %+v", col)
	}
}
