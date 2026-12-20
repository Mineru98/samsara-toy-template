package application

import (
	"context"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/card"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

type CardService struct {
	cards card.Repository
	now   func() time.Time
}

func NewCardService(cards card.Repository) *CardService {
	return &CardService{
		cards: cards,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

func (s *CardService) CreateCard(ctx context.Context, input CreateCardInput) (CardDTO, error) {
	columnID, err := column.ParseID(input.ColumnID)
	if err != nil {
		return CardDTO{}, MapError(err)
	}

	initialPos := 0
	if input.Position != nil {
		if err := domain.ValidatePosition(*input.Position, "position"); err != nil {
			return CardDTO{}, MapError(err)
		}
		initialPos = *input.Position
	}

	c, err := card.New("", columnID, input.Title, input.Description, initialPos, s.now())
	if err != nil {
		return CardDTO{}, MapError(err)
	}

	created, err := s.cards.Create(ctx, c, input.Position)
	if err != nil {
		return CardDTO{}, MapError(err)
	}
	return toCardDTO(created), nil
}

func (s *CardService) UpdateCard(ctx context.Context, input UpdateCardInput) (CardDTO, error) {
	cardID, err := card.ParseID(input.CardID)
	if err != nil {
		return CardDTO{}, MapError(err)
	}

	existing, err := s.cards.GetByID(ctx, cardID)
	if err != nil {
		return CardDTO{}, MapError(err)
	}

	if err := existing.Update(input.Title, input.Description, s.now()); err != nil {
		return CardDTO{}, MapError(err)
	}

	updated, err := s.cards.Update(ctx, existing)
	if err != nil {
		return CardDTO{}, MapError(err)
	}
	return toCardDTO(updated), nil
}

func (s *CardService) MoveCard(ctx context.Context, input MoveCardInput) (CardDTO, error) {
	cardID, err := card.ParseID(input.CardID)
	if err != nil {
		return CardDTO{}, MapError(err)
	}

	targetColumnID, err := column.ParseID(input.TargetColumnID)
	if err != nil {
		return CardDTO{}, MapError(err)
	}

	if input.Position != nil {
		if err := domain.ValidatePosition(*input.Position, "position"); err != nil {
			return CardDTO{}, MapError(err)
		}
	}

	moved, err := s.cards.Move(ctx, cardID, targetColumnID, input.Position, s.now())
	if err != nil {
		return CardDTO{}, MapError(err)
	}
	return toCardDTO(moved), nil
}

func (s *CardService) DeleteCard(ctx context.Context, rawCardID string) error {
	cardID, err := card.ParseID(rawCardID)
	if err != nil {
		return MapError(err)
	}
	if err := s.cards.Delete(ctx, cardID); err != nil {
		return MapError(err)
	}
	return nil
}
