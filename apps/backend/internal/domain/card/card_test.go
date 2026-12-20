package card_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/card"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

func TestNewCard(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	colID := column.NewID()

	c, err := card.New("", colID, "  Draft OpenAPI spec  ", "  Include Problem Details  ", 0, now)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if c.ID == "" || c.Title != "Draft OpenAPI spec" || c.Description != "Include Problem Details" {
		t.Fatalf("unexpected card: %+v", c)
	}

	if _, err := card.New("", colID, "", "desc", 0, now); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty title, got %v", err)
	}

	if _, err := card.New("", colID, "Task", "desc", -1, now); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for negative position, got %v", err)
	}

	tooLong := strings.Repeat("c", card.MaxTitleLength+1)
	if _, err := card.New("", colID, tooLong, "", 0, now); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for long title, got %v", err)
	}
}

func TestCardUpdateAndMove(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	colA := column.NewID()
	colB := column.NewID()

	c, err := card.New("", colA, "Task 1", "", 0, now)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	if err := c.Update(nil, nil, now.Add(time.Second)); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation on empty update, got %v", err)
	}

	nextDesc := "Details added"
	if err := c.Update(nil, &nextDesc, now.Add(time.Second)); err != nil {
		t.Fatalf("unexpected update error: %v", err)
	}
	if c.Description != "Details added" || c.Title != "Task 1" {
		t.Fatalf("unexpected card after update: %+v", c)
	}

	if err := c.MoveTo(colB, -1, now.Add(2*time.Second)); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for negative target position, got %v", err)
	}

	if err := c.MoveTo(colB, 1, now.Add(2*time.Second)); err != nil {
		t.Fatalf("unexpected move error: %v", err)
	}
	if c.ColumnID != colB || c.Position != 1 {
		t.Fatalf("unexpected card after move: %+v", c)
	}
}
