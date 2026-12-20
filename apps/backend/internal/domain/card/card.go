package card

import (
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

const (
	MaxTitleLength       = 120
	MaxDescriptionLength = 2000
)

type ID string

func NewID() ID {
	return ID(domain.NewUUID())
}

func ParseID(raw string) (ID, error) {
	id, err := domain.ValidateID(raw, "cardId")
	if err != nil {
		return "", err
	}
	return ID(id), nil
}

func (id ID) String() string {
	return string(id)
}

type Card struct {
	ID          ID
	ColumnID    column.ID
	Title       string
	Description string
	Position    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func New(id ID, columnID column.ID, title, description string, position int, now time.Time) (Card, error) {
	if id == "" {
		id = NewID()
	} else {
		parsed, err := ParseID(string(id))
		if err != nil {
			return Card{}, err
		}
		id = parsed
	}

	validColumnID, err := column.ParseID(string(columnID))
	if err != nil {
		return Card{}, err
	}

	validTitle, err := domain.ValidateTitle(title, MaxTitleLength, "title")
	if err != nil {
		return Card{}, err
	}

	validDescription, err := domain.ValidateDescription(description, MaxDescriptionLength, "description")
	if err != nil {
		return Card{}, err
	}

	if err := domain.ValidatePosition(position, "position"); err != nil {
		return Card{}, err
	}

	ts := now.UTC()
	return Card{
		ID:          id,
		ColumnID:    validColumnID,
		Title:       validTitle,
		Description: validDescription,
		Position:    position,
		CreatedAt:   ts,
		UpdatedAt:   ts,
	}, nil
}

func (c *Card) Update(title, description *string, now time.Time) error {
	if title == nil && description == nil {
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

	nextDescription := c.Description
	if description != nil {
		validDescription, err := domain.ValidateDescription(*description, MaxDescriptionLength, "description")
		if err != nil {
			return err
		}
		nextDescription = validDescription
	}

	c.Title = nextTitle
	c.Description = nextDescription
	c.UpdatedAt = now.UTC()
	return nil
}

func (c *Card) MoveTo(targetColumnID column.ID, position int, now time.Time) error {
	validColumnID, err := column.ParseID(string(targetColumnID))
	if err != nil {
		return err
	}
	if err := domain.ValidatePosition(position, "position"); err != nil {
		return err
	}
	c.ColumnID = validColumnID
	c.Position = position
	c.UpdatedAt = now.UTC()
	return nil
}
