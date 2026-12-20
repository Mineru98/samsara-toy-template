package board

import (
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
)

const (
	MaxTitleLength       = 80
	MaxDescriptionLength = 500
)

type ID string

func NewID() ID {
	return ID(domain.NewUUID())
}

func ParseID(raw string) (ID, error) {
	id, err := domain.ValidateID(raw, "boardId")
	if err != nil {
		return "", err
	}
	return ID(id), nil
}

func (id ID) String() string {
	return string(id)
}

type Board struct {
	ID          ID
	Title       string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Summary struct {
	Board       Board
	ColumnCount int
	CardCount   int
}

func New(id ID, title, description string, now time.Time) (Board, error) {
	if id == "" {
		id = NewID()
	} else {
		parsed, err := ParseID(string(id))
		if err != nil {
			return Board{}, err
		}
		id = parsed
	}

	validTitle, err := domain.ValidateTitle(title, MaxTitleLength, "title")
	if err != nil {
		return Board{}, err
	}

	validDescription, err := domain.ValidateDescription(description, MaxDescriptionLength, "description")
	if err != nil {
		return Board{}, err
	}

	ts := now.UTC()
	return Board{
		ID:          id,
		Title:       validTitle,
		Description: validDescription,
		CreatedAt:   ts,
		UpdatedAt:   ts,
	}, nil
}

func (b *Board) Update(title, description *string, now time.Time) error {
	if title == nil && description == nil {
		return domain.ValidationError("EMPTY_PATCH", "body", "at least one field must be provided")
	}

	nextTitle := b.Title
	if title != nil {
		validTitle, err := domain.ValidateTitle(*title, MaxTitleLength, "title")
		if err != nil {
			return err
		}
		nextTitle = validTitle
	}

	nextDescription := b.Description
	if description != nil {
		validDescription, err := domain.ValidateDescription(*description, MaxDescriptionLength, "description")
		if err != nil {
			return err
		}
		nextDescription = validDescription
	}

	b.Title = nextTitle
	b.Description = nextDescription
	b.UpdatedAt = now.UTC()
	return nil
}
