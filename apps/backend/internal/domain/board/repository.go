package board

import "context"

type Repository interface {
	List(ctx context.Context, query string) ([]Summary, error)
	GetByID(ctx context.Context, id ID) (Board, error)
	Create(ctx context.Context, b Board, defaultColumnTitles []string) (Board, error)
	Update(ctx context.Context, b Board) (Board, error)
	Delete(ctx context.Context, id ID) error
}
