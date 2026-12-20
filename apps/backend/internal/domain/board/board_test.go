package board_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
)

func TestNewBoard(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)

	t.Run("creates board with trimmed fields and generated id", func(t *testing.T) {
		b, err := board.New("", "  Roadmap  ", "  Q1 priorities  ", now)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if b.ID == "" {
			t.Fatal("expected generated board id")
		}
		if b.Title != "Roadmap" {
			t.Fatalf("expected trimmed title Roadmap, got %q", b.Title)
		}
		if b.Description != "Q1 priorities" {
			t.Fatalf("expected trimmed description, got %q", b.Description)
		}
		if !b.CreatedAt.Equal(now) || !b.UpdatedAt.Equal(now) {
			t.Fatalf("unexpected timestamps: created=%v updated=%v", b.CreatedAt, b.UpdatedAt)
		}
	})

	t.Run("rejects blank title", func(t *testing.T) {
		_, err := board.New("", "   ", "", now)
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("rejects title exceeding max length", func(t *testing.T) {
		longTitle := strings.Repeat("a", board.MaxTitleLength+1)
		_, err := board.New("", longTitle, "", now)
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("rejects description exceeding max length", func(t *testing.T) {
		longDesc := strings.Repeat("d", board.MaxDescriptionLength+1)
		_, err := board.New("", "Valid", longDesc, now)
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})
}

func TestBoardUpdate(t *testing.T) {
	createdAt := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Minute)

	b, err := board.New("", "Initial", "Notes", createdAt)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	if err := b.Update(nil, nil, updatedAt); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation on empty patch, got %v", err)
	}

	blank := "   "
	if err := b.Update(&blank, nil, updatedAt); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation on blank title, got %v", err)
	}
	if b.Title != "Initial" {
		t.Fatalf("expected failed update to leave title unchanged, got %q", b.Title)
	}

	nextTitle := "  Sprint 12  "
	if err := b.Update(&nextTitle, nil, updatedAt); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.Title != "Sprint 12" || b.Description != "Notes" || !b.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("unexpected board after update: %+v", b)
	}
}
