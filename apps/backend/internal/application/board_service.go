package application

import (
	"context"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/card"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

type BoardService struct {
	boards  board.Repository
	columns column.Repository
	cards   card.Repository
	now     func() time.Time
}

func NewBoardService(boards board.Repository, columns column.Repository, cards card.Repository) *BoardService {
	return &BoardService{
		boards:  boards,
		columns: columns,
		cards:   cards,
		now:     func() time.Time { return time.Now().UTC() },
	}
}

func (s *BoardService) ListBoards(ctx context.Context, query string) ([]BoardSummaryDTO, error) {
	summaries, err := s.boards.List(ctx, query)
	if err != nil {
		return nil, MapError(err)
	}
	result := make([]BoardSummaryDTO, 0, len(summaries))
	for _, item := range summaries {
		result = append(result, toBoardSummaryDTO(item))
	}
	return result, nil
}

func (s *BoardService) GetBoardDetail(ctx context.Context, rawBoardID string) (BoardDetailDTO, error) {
	boardID, err := board.ParseID(rawBoardID)
	if err != nil {
		return BoardDetailDTO{}, MapError(err)
	}

	b, err := s.boards.GetByID(ctx, boardID)
	if err != nil {
		return BoardDetailDTO{}, MapError(err)
	}

	cols, err := s.columns.ListByBoardID(ctx, boardID)
	if err != nil {
		return BoardDetailDTO{}, MapError(err)
	}

	cards, err := s.cards.ListByBoardID(ctx, boardID)
	if err != nil {
		return BoardDetailDTO{}, MapError(err)
	}

	return buildBoardDetailDTO(b, cols, cards), nil
}

func (s *BoardService) CreateBoard(ctx context.Context, input CreateBoardInput) (BoardDetailDTO, error) {
	b, err := board.New("", input.Title, input.Description, s.now())
	if err != nil {
		return BoardDetailDTO{}, MapError(err)
	}

	var defaultCols []string
	if input.WithDefaultColumns {
		defaultCols = column.DefaultTitles
	}

	created, err := s.boards.Create(ctx, b, defaultCols)
	if err != nil {
		return BoardDetailDTO{}, MapError(err)
	}

	cols, err := s.columns.ListByBoardID(ctx, created.ID)
	if err != nil {
		return BoardDetailDTO{}, MapError(err)
	}

	return buildBoardDetailDTO(created, cols, nil), nil
}

func (s *BoardService) UpdateBoard(ctx context.Context, input UpdateBoardInput) (BoardDTO, error) {
	boardID, err := board.ParseID(input.BoardID)
	if err != nil {
		return BoardDTO{}, MapError(err)
	}

	existing, err := s.boards.GetByID(ctx, boardID)
	if err != nil {
		return BoardDTO{}, MapError(err)
	}

	if err := existing.Update(input.Title, input.Description, s.now()); err != nil {
		return BoardDTO{}, MapError(err)
	}

	updated, err := s.boards.Update(ctx, existing)
	if err != nil {
		return BoardDTO{}, MapError(err)
	}

	return toBoardDTO(updated), nil
}

func (s *BoardService) DeleteBoard(ctx context.Context, rawBoardID string) error {
	boardID, err := board.ParseID(rawBoardID)
	if err != nil {
		return MapError(err)
	}
	if err := s.boards.Delete(ctx, boardID); err != nil {
		return MapError(err)
	}
	return nil
}
