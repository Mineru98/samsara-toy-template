package application

import (
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/card"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

type BoardSummaryDTO struct {
	ID          string
	Title       string
	Description string
	ColumnCount int
	CardCount   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type BoardDTO struct {
	ID          string
	Title       string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type BoardDetailDTO struct {
	ID          string
	Title       string
	Description string
	Columns     []ColumnWithCardsDTO
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ColumnDTO struct {
	ID        string
	BoardID   string
	Title     string
	Position  int
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ColumnWithCardsDTO struct {
	ID        string
	BoardID   string
	Title     string
	Position  int
	Cards     []CardDTO
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CardDTO struct {
	ID          string
	ColumnID    string
	Title       string
	Description string
	Position    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateBoardInput struct {
	Title              string
	Description        string
	WithDefaultColumns bool
}

type UpdateBoardInput struct {
	BoardID     string
	Title       *string
	Description *string
}

type CreateColumnInput struct {
	BoardID  string
	Title    string
	Position *int
}

type UpdateColumnInput struct {
	ColumnID string
	Title    *string
	Position *int
}

type CreateCardInput struct {
	ColumnID    string
	Title       string
	Description string
	Position    *int
}

type UpdateCardInput struct {
	CardID      string
	Title       *string
	Description *string
}

type MoveCardInput struct {
	CardID         string
	TargetColumnID string
	Position       *int
}

func toBoardDTO(b board.Board) BoardDTO {
	return BoardDTO{
		ID:          b.ID.String(),
		Title:       b.Title,
		Description: b.Description,
		CreatedAt:   b.CreatedAt,
		UpdatedAt:   b.UpdatedAt,
	}
}

func toBoardSummaryDTO(s board.Summary) BoardSummaryDTO {
	return BoardSummaryDTO{
		ID:          s.Board.ID.String(),
		Title:       s.Board.Title,
		Description: s.Board.Description,
		ColumnCount: s.ColumnCount,
		CardCount:   s.CardCount,
		CreatedAt:   s.Board.CreatedAt,
		UpdatedAt:   s.Board.UpdatedAt,
	}
}

func toColumnDTO(c column.Column) ColumnDTO {
	return ColumnDTO{
		ID:        c.ID.String(),
		BoardID:   c.BoardID.String(),
		Title:     c.Title,
		Position:  c.Position,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func toCardDTO(c card.Card) CardDTO {
	return CardDTO{
		ID:          c.ID.String(),
		ColumnID:    c.ColumnID.String(),
		Title:       c.Title,
		Description: c.Description,
		Position:    c.Position,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

func buildBoardDetailDTO(b board.Board, cols []column.Column, cards []card.Card) BoardDetailDTO {
	cardsByCol := make(map[column.ID][]CardDTO, len(cols))
	for _, k := range cards {
		cardsByCol[k.ColumnID] = append(cardsByCol[k.ColumnID], toCardDTO(k))
	}

	colDTOs := make([]ColumnWithCardsDTO, 0, len(cols))
	for _, col := range cols {
		colCards := cardsByCol[col.ID]
		if colCards == nil {
			colCards = make([]CardDTO, 0)
		}
		colDTOs = append(colDTOs, ColumnWithCardsDTO{
			ID:        col.ID.String(),
			BoardID:   col.BoardID.String(),
			Title:     col.Title,
			Position:  col.Position,
			Cards:     colCards,
			CreatedAt: col.CreatedAt,
			UpdatedAt: col.UpdatedAt,
		})
	}

	return BoardDetailDTO{
		ID:          b.ID.String(),
		Title:       b.Title,
		Description: b.Description,
		Columns:     colDTOs,
		CreatedAt:   b.CreatedAt,
		UpdatedAt:   b.UpdatedAt,
	}
}
