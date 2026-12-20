package httpapi

import (
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/application"
)

type HealthBody struct {
	Status string `json:"status" example:"ok" doc:"Service health status."`
}

type HealthOutput struct {
	Body HealthBody
}

type BoardSummaryResponse struct {
	ID          string    `json:"id" example:"7a7f6c9a-9f81-4f88-9b70-0cf50b214901" doc:"Unique board identifier."`
	Title       string    `json:"title" example:"Product Launch Roadmap" doc:"Board title (1-80 characters)."`
	Description string    `json:"description" example:"Q1 release milestones and engineering tasks." doc:"Optional board summary (0-500 characters)."`
	ColumnCount int       `json:"columnCount" example:"3" doc:"Total number of columns in the board."`
	CardCount   int       `json:"cardCount" example:"4" doc:"Total number of cards across all columns in the board."`
	CreatedAt   time.Time `json:"createdAt" example:"2026-12-20T09:00:00Z" doc:"UTC creation timestamp in RFC 3339 format."`
	UpdatedAt   time.Time `json:"updatedAt" example:"2026-12-20T09:05:00Z" doc:"UTC last update timestamp in RFC 3339 format."`
}

type BoardResponse struct {
	ID          string    `json:"id" example:"7a7f6c9a-9f81-4f88-9b70-0cf50b214901" doc:"Unique board identifier."`
	Title       string    `json:"title" example:"Product Launch Roadmap" doc:"Board title (1-80 characters)."`
	Description string    `json:"description" example:"Q1 release milestones and engineering tasks." doc:"Optional board summary (0-500 characters)."`
	CreatedAt   time.Time `json:"createdAt" example:"2026-12-20T09:00:00Z" doc:"UTC creation timestamp in RFC 3339 format."`
	UpdatedAt   time.Time `json:"updatedAt" example:"2026-12-20T09:05:00Z" doc:"UTC last update timestamp in RFC 3339 format."`
}

type CardResponse struct {
	ID          string    `json:"id" example:"c1e4a0c3-3be4-4821-8de2-9a21f4318801" doc:"Unique card identifier."`
	ColumnID    string    `json:"columnId" example:"0f6e2b4b-7584-4784-b8f7-10529e312001" doc:"Identifier of the parent column."`
	Title       string    `json:"title" example:"Define Huma OpenAPI schemas" doc:"Card title (1-120 characters)."`
	Description string    `json:"description" example:"Add examples and RFC 9457 Problem Details for each status code." doc:"Detailed card notes (0-2000 characters)."`
	Position    int       `json:"position" example:"0" doc:"Zero-based order of the card within its column."`
	CreatedAt   time.Time `json:"createdAt" example:"2026-12-20T09:00:00Z" doc:"UTC creation timestamp in RFC 3339 format."`
	UpdatedAt   time.Time `json:"updatedAt" example:"2026-12-20T09:05:00Z" doc:"UTC last update timestamp in RFC 3339 format."`
}

type ColumnResponse struct {
	ID        string    `json:"id" example:"0f6e2b4b-7584-4784-b8f7-10529e312001" doc:"Unique column identifier."`
	BoardID   string    `json:"boardId" example:"7a7f6c9a-9f81-4f88-9b70-0cf50b214901" doc:"Identifier of the parent board."`
	Title     string    `json:"title" example:"To Do" doc:"Column title (1-60 characters, unique per board)."`
	Position  int       `json:"position" example:"0" doc:"Zero-based horizontal order of the column in its board."`
	CreatedAt time.Time `json:"createdAt" example:"2026-12-20T09:00:00Z" doc:"UTC creation timestamp in RFC 3339 format."`
	UpdatedAt time.Time `json:"updatedAt" example:"2026-12-20T09:05:00Z" doc:"UTC last update timestamp in RFC 3339 format."`
}

type ColumnWithCardsResponse struct {
	ID        string         `json:"id" example:"0f6e2b4b-7584-4784-b8f7-10529e312001" doc:"Unique column identifier."`
	BoardID   string         `json:"boardId" example:"7a7f6c9a-9f81-4f88-9b70-0cf50b214901" doc:"Identifier of the parent board."`
	Title     string         `json:"title" example:"To Do" doc:"Column title (1-60 characters, unique per board)."`
	Position  int            `json:"position" example:"0" doc:"Zero-based horizontal order of the column in its board."`
	Cards     []CardResponse `json:"cards" doc:"Ordered list of cards inside this column."`
	CreatedAt time.Time      `json:"createdAt" example:"2026-12-20T09:00:00Z" doc:"UTC creation timestamp in RFC 3339 format."`
	UpdatedAt time.Time      `json:"updatedAt" example:"2026-12-20T09:05:00Z" doc:"UTC last update timestamp in RFC 3339 format."`
}

type BoardDetailResponse struct {
	ID          string                    `json:"id" example:"7a7f6c9a-9f81-4f88-9b70-0cf50b214901" doc:"Unique board identifier."`
	Title       string                    `json:"title" example:"Product Launch Roadmap" doc:"Board title (1-80 characters)."`
	Description string                    `json:"description" example:"Q1 release milestones and engineering tasks." doc:"Optional board summary (0-500 characters)."`
	Columns     []ColumnWithCardsResponse `json:"columns" doc:"Ordered columns belonging to this board, each containing its ordered cards."`
	CreatedAt   time.Time                 `json:"createdAt" example:"2026-12-20T09:00:00Z" doc:"UTC creation timestamp in RFC 3339 format."`
	UpdatedAt   time.Time                 `json:"updatedAt" example:"2026-12-20T09:05:00Z" doc:"UTC last update timestamp in RFC 3339 format."`
}

type ListBoardsInput struct {
	Query string `query:"q" maxLength:"80" example:"Roadmap" doc:"Optional case-insensitive substring filter applied to board title and description."`
}

type ListBoardsBody struct {
	Items []BoardSummaryResponse `json:"items" doc:"Boards ordered by creation time ascending."`
}

type ListBoardsOutput struct {
	Body ListBoardsBody
}

type CreateBoardBody struct {
	Title              string `json:"title" minLength:"1" maxLength:"80" example:"Sprint 24" doc:"Board title. Trimmed whitespace must not be empty."`
	Description        string `json:"description,omitempty" maxLength:"500" example:"Backend and frontend deliverables for Sprint 24." doc:"Optional board description."`
	WithDefaultColumns bool   `json:"withDefaultColumns,omitempty" example:"true" doc:"When true, automatically creates To Do, In Progress, and Done columns."`
}

type CreateBoardInput struct {
	Body CreateBoardBody
}

type BoardPathInput struct {
	BoardID string `path:"boardId" minLength:"1" example:"7a7f6c9a-9f81-4f88-9b70-0cf50b214901" doc:"Unique board identifier."`
}

type UpdateBoardBody struct {
	Title       *string `json:"title,omitempty" minLength:"1" maxLength:"80" example:"Sprint 24 (Updated)" doc:"Updated board title."`
	Description *string `json:"description,omitempty" maxLength:"500" example:"Updated sprint scope." doc:"Updated board description."`
}

type UpdateBoardInput struct {
	BoardID string `path:"boardId" minLength:"1" example:"7a7f6c9a-9f81-4f88-9b70-0cf50b214901" doc:"Unique board identifier."`
	Body    UpdateBoardBody
}

type BoardDetailOutput struct {
	Body BoardDetailResponse
}

type BoardOutput struct {
	Body BoardResponse
}

type CreateColumnBody struct {
	Title    string `json:"title" minLength:"1" maxLength:"60" example:"To Do" doc:"Column title. Must be unique within the same board (case-insensitive)."`
	Position *int   `json:"position,omitempty" minimum:"0" example:"0" doc:"Optional zero-based insert position. Omit to append at the end."`
}

type CreateColumnInput struct {
	BoardID string `path:"boardId" minLength:"1" example:"7a7f6c9a-9f81-4f88-9b70-0cf50b214901" doc:"Identifier of the board that will own the column."`
	Body    CreateColumnBody
}

type ColumnPathInput struct {
	ColumnID string `path:"columnId" minLength:"1" example:"0f6e2b4b-7584-4784-b8f7-10529e312001" doc:"Unique column identifier."`
}

type UpdateColumnBody struct {
	Title    *string `json:"title,omitempty" minLength:"1" maxLength:"60" example:"In Review" doc:"Updated column title (case-insensitively unique per board)."`
	Position *int    `json:"position,omitempty" minimum:"0" example:"1" doc:"Updated zero-based horizontal position within the board."`
}

type UpdateColumnInput struct {
	ColumnID string `path:"columnId" minLength:"1" example:"0f6e2b4b-7584-4784-b8f7-10529e312001" doc:"Unique column identifier."`
	Body     UpdateColumnBody
}

type ColumnOutput struct {
	Body ColumnResponse
}

type CreateCardBody struct {
	Title       string `json:"title" minLength:"1" maxLength:"120" example:"Implement card move endpoint" doc:"Card title. Trimmed whitespace must not be empty."`
	Description string `json:"description,omitempty" maxLength:"2000" example:"Support intra-column and cross-column ordering inside a single SQLite transaction." doc:"Optional card description."`
	Position    *int   `json:"position,omitempty" minimum:"0" example:"0" doc:"Optional zero-based insert index inside the column. Omit to append at the bottom."`
}

type CreateCardInput struct {
	ColumnID string `path:"columnId" minLength:"1" example:"0f6e2b4b-7584-4784-b8f7-10529e312001" doc:"Identifier of the column that will contain the card."`
	Body     CreateCardBody
}

type CardPathInput struct {
	CardID string `path:"cardId" minLength:"1" example:"c1e4a0c3-3be4-4821-8de2-9a21f4318801" doc:"Unique card identifier."`
}

type UpdateCardBody struct {
	Title       *string `json:"title,omitempty" minLength:"1" maxLength:"120" example:"Implement transactional card move" doc:"Updated card title."`
	Description *string `json:"description,omitempty" maxLength:"2000" example:"Added dense reindexing tests." doc:"Updated card description."`
}

type UpdateCardInput struct {
	CardID string `path:"cardId" minLength:"1" example:"c1e4a0c3-3be4-4821-8de2-9a21f4318801" doc:"Unique card identifier."`
	Body   UpdateCardBody
}

type MoveCardBody struct {
	TargetColumnID string `json:"targetColumnId" minLength:"1" example:"88a2e552-c62d-4f66-9214-83bb8f1c0002" doc:"Destination column identifier on the same board."`
	Position       *int   `json:"position,omitempty" minimum:"0" example:"0" doc:"Optional zero-based target index in the destination column. Omit to append to the end."`
}

type MoveCardInput struct {
	CardID string `path:"cardId" minLength:"1" example:"c1e4a0c3-3be4-4821-8de2-9a21f4318801" doc:"Unique card identifier."`
	Body   MoveCardBody
}

type CardOutput struct {
	Body CardResponse
}

type EmptyOutput struct{}

func toBoardSummaryResponse(dto application.BoardSummaryDTO) BoardSummaryResponse {
	return BoardSummaryResponse{
		ID:          dto.ID,
		Title:       dto.Title,
		Description: dto.Description,
		ColumnCount: dto.ColumnCount,
		CardCount:   dto.CardCount,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

func toBoardResponse(dto application.BoardDTO) BoardResponse {
	return BoardResponse{
		ID:          dto.ID,
		Title:       dto.Title,
		Description: dto.Description,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

func toCardResponse(dto application.CardDTO) CardResponse {
	return CardResponse{
		ID:          dto.ID,
		ColumnID:    dto.ColumnID,
		Title:       dto.Title,
		Description: dto.Description,
		Position:    dto.Position,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

func toColumnResponse(dto application.ColumnDTO) ColumnResponse {
	return ColumnResponse{
		ID:        dto.ID,
		BoardID:   dto.BoardID,
		Title:     dto.Title,
		Position:  dto.Position,
		CreatedAt: dto.CreatedAt,
		UpdatedAt: dto.UpdatedAt,
	}
}

func toBoardDetailResponse(dto application.BoardDetailDTO) BoardDetailResponse {
	columns := make([]ColumnWithCardsResponse, 0, len(dto.Columns))
	for _, col := range dto.Columns {
		cards := make([]CardResponse, 0, len(col.Cards))
		for _, k := range col.Cards {
			cards = append(cards, toCardResponse(k))
		}
		columns = append(columns, ColumnWithCardsResponse{
			ID:        col.ID,
			BoardID:   col.BoardID,
			Title:     col.Title,
			Position:  col.Position,
			Cards:     cards,
			CreatedAt: col.CreatedAt,
			UpdatedAt: col.UpdatedAt,
		})
	}
	return BoardDetailResponse{
		ID:          dto.ID,
		Title:       dto.Title,
		Description: dto.Description,
		Columns:     columns,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}
