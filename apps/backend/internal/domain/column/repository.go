package column

import (
	"context"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
)

type Repository interface {
	ListByBoardID(ctx context.Context, boardID board.ID) ([]Column, error)
	GetByID(ctx context.Context, id ID) (Column, error)
	Create(ctx context.Context, c Column, requestedPosition *int) (Column, error)
	Update(ctx context.Context, c Column, reposition bool) (Column, error)
	Delete(ctx context.Context, id ID) error
}
