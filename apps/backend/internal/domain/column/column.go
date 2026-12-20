package column

import (
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
)

const MaxTitleLength = 60

var DefaultTitles = []string{"To Do", "In Progress", "Done"}

type ID string

func NewID() ID {
	return ID(domain.NewUUID())
}

func ParseID(raw string) (ID, error) {
	id, err := domain.ValidateID(raw, "columnId")
	if err != nil {
		return "", err
	}
	return ID(id), nil
}

func (id ID) String() string {
	return string(id)
}

type Column struct {
	ID        ID
	BoardID   board.ID
	Title     string
	Position  int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func New(id ID, boardID board.ID, title string, position int, now time.Time) (Column, error) {
	if id == "" {
		id = NewID()
	} else {
		parsed, err := ParseID(string(id))
		if err != nil {
			return Column{}, err
		}
		id = parsed
	}

	validBoardID, err := board.ParseID(string(boardID))
	if err != nil {
		return Column{}, err
	}

	validTitle, err := domain.ValidateTitle(title, MaxTitleLength, "title")
	if err != nil {
		return Column{}, err
	}

	if err := domain.ValidatePosition(position, "position"); err != nil {
		return Column{}, err
	}

	ts := now.UTC()
	return Column{
		ID:        id,
		BoardID:   validBoardID,
		Title:     validTitle,
		Position:  position,
		CreatedAt: ts,
		UpdatedAt: ts,
	}, nil
}

func (c *Column) Update(title *string, position *int, now time.Time) error {
	if title == nil && position == nil {
		return domain.ValidationError("EMPTY_PATCH", "body", "at least one field must be provided")
	}

	nextTitle := c.Title
	if title != nil {
		validTitle, err := domain.ValidateTitle(*title, MaxTitleLength, "title")
		if err != nil {
			return err
		}
		nextTitle = validTitle
	}

	nextPosition := c.Position
	if position != nil {
		if err := domain.ValidatePosition(*position, "position"); err != nil {
			return err
		}
		nextPosition = *position
	}

	c.Title = nextTitle
	c.Position = nextPosition
	c.UpdatedAt = now.UTC()
	return nil
}
