package application

import (
	"context"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

type ColumnService struct {
	columns column.Repository
	now     func() time.Time
}

func NewColumnService(columns column.Repository) *ColumnService {
	return &ColumnService{
		columns: columns,
		now:     func() time.Time { return time.Now().UTC() },
	}
}

func (s *ColumnService) CreateColumn(ctx context.Context, input CreateColumnInput) (ColumnDTO, error) {
	boardID, err := board.ParseID(input.BoardID)
	if err != nil {
		return ColumnDTO{}, MapError(err)
	}

	initialPos := 0
	if input.Position != nil {
		if err := domain.ValidatePosition(*input.Position, "position"); err != nil {
			return ColumnDTO{}, MapError(err)
		}
		initialPos = *input.Position
	}

	col, err := column.New("", boardID, input.Title, initialPos, s.now())
	if err != nil {
		return ColumnDTO{}, MapError(err)
	}

	created, err := s.columns.Create(ctx, col, input.Position)
	if err != nil {
		return ColumnDTO{}, MapError(err)
	}
	return toColumnDTO(created), nil
}

func (s *ColumnService) UpdateColumn(ctx context.Context, input UpdateColumnInput) (ColumnDTO, error) {
	columnID, err := column.ParseID(input.ColumnID)
	if err != nil {
		return ColumnDTO{}, MapError(err)
	}

	existing, err := s.columns.GetByID(ctx, columnID)
	if err != nil {
		return ColumnDTO{}, MapError(err)
	}

	if err := existing.Update(input.Title, input.Position, s.now()); err != nil {
		return ColumnDTO{}, MapError(err)
	}

	updated, err := s.columns.Update(ctx, existing, input.Position != nil)
	if err != nil {
		return ColumnDTO{}, MapError(err)
	}
	return toColumnDTO(updated), nil
}

func (s *ColumnService) DeleteColumn(ctx context.Context, rawColumnID string) error {
	columnID, err := column.ParseID(rawColumnID)
	if err != nil {
		return MapError(err)
	}
	if err := s.columns.Delete(ctx, columnID); err != nil {
		return MapError(err)
	}
	return nil
}
