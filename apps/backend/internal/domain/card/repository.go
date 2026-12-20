package card

import (
	"context"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

type Repository interface {
	ListByBoardID(ctx context.Context, boardID board.ID) ([]Card, error)
	ListByColumnID(ctx context.Context, columnID column.ID) ([]Card, error)
	GetByID(ctx context.Context, id ID) (Card, error)
	Create(ctx context.Context, c Card, requestedPosition *int) (Card, error)
	Update(ctx context.Context, c Card) (Card, error)
	Move(ctx context.Context, id ID, targetColumnID column.ID, requestedPosition *int, now time.Time) (Card, error)
	Delete(ctx context.Context, id ID) error
}
