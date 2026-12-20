package sqlite

import (
	"errors"
	"fmt"
	"time"

	moderncsqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/card"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(raw string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse sqlite timestamp %q: %w", raw, err)
	}
	return t.UTC(), nil
}

type boardRow struct {
	id          string
	title       string
	description string
	createdAt   string
	updatedAt   string
}

func (r boardRow) toDomain() (board.Board, error) {
	createdAt, err := parseTime(r.createdAt)
	if err != nil {
		return board.Board{}, err
	}
	updatedAt, err := parseTime(r.updatedAt)
	if err != nil {
		return board.Board{}, err
	}
	return board.Board{
		ID:          board.ID(r.id),
		Title:       r.title,
		Description: r.description,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

type columnRow struct {
	id        string
	boardID   string
	title     string
	position  int
	createdAt string
	updatedAt string
}

func (r columnRow) toDomain() (column.Column, error) {
	createdAt, err := parseTime(r.createdAt)
	if err != nil {
		return column.Column{}, err
	}
	updatedAt, err := parseTime(r.updatedAt)
	if err != nil {
		return column.Column{}, err
	}
	return column.Column{
		ID:        column.ID(r.id),
		BoardID:   board.ID(r.boardID),
		Title:     r.title,
		Position:  r.position,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

type cardRow struct {
	id          string
	columnID    string
	title       string
	description string
	position    int
	createdAt   string
	updatedAt   string
}

func (r cardRow) toDomain() (card.Card, error) {
	createdAt, err := parseTime(r.createdAt)
	if err != nil {
		return card.Card{}, err
	}
	updatedAt, err := parseTime(r.updatedAt)
	if err != nil {
		return card.Card{}, err
	}
	return card.Card{
		ID:          card.ID(r.id),
		ColumnID:    column.ID(r.columnID),
		Title:       r.title,
		Description: r.description,
		Position:    r.position,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

func isUniqueConstraintError(err error) bool {
	var sqliteErr *moderncsqlite.Error
	if errors.As(err, &sqliteErr) {
		return sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
	}
	return false
}

func clampIndex(requested *int, maxLen int) int {
	if requested == nil || *requested >= maxLen {
		return maxLen
	}
	if *requested < 0 {
		return 0
	}
	return *requested
}

func insertAt(items []string, idx int, value string) []string {
	result := make([]string, 0, len(items)+1)
	result = append(result, items[:idx]...)
	result = append(result, value)
	result = append(result, items[idx:]...)
	return result
}

func removeItem(items []string, target string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item != target {
			result = append(result, item)
		}
	}
	return result
}
