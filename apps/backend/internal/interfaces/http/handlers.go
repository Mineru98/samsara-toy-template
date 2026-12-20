package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/application"
)

func RegisterRoutes(
	api huma.API,
	boards *application.BoardService,
	columns *application.ColumnService,
	cards *application.CardService,
) {
	registerHealthRoutes(api)
	registerBoardRoutes(api, boards)
	registerColumnRoutes(api, columns)
	registerCardRoutes(api, cards)
}

func registerHealthRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-health",
		Method:      http.MethodGet,
		Path:        "/health",
		Tags:        []string{"System"},
		Summary:     "Check API health",
		Description: "Returns service readiness for local development scripts and container health probes.",
		Responses: buildResponses(
			api,
			http.StatusOK,
			"Service is ready to accept requests.",
			map[string]*huma.Example{
				"healthy": {
					Summary: "Healthy response",
					Value:   map[string]any{"status": "ok"},
				},
			},
			internalErrorSpec("/health"),
		),
	}, func(_ context.Context, _ *struct{}) (*HealthOutput, error) {
		return &HealthOutput{Body: HealthBody{Status: "ok"}}, nil
	})
}

func registerBoardRoutes(api huma.API, boards *application.BoardService) {
	huma.Register(api, huma.Operation{
		OperationID: "list-boards",
		Method:      http.MethodGet,
		Path:        "/boards",
		Tags:        []string{"Boards"},
		Summary:     "List boards",
		Description: "Lists all boards ordered by creation time ascending with column and card counts. Pass `q` to filter by title or description.",
		Responses: buildResponses(
			api,
			http.StatusOK,
			"Boards retrieved successfully.",
			map[string]*huma.Example{
				"boardList": {
					Summary: "Workspace boards with counts",
					Value: map[string]any{
						"items": []map[string]any{
							{
								"id":          "7a7f6c9a-9f81-4f88-9b70-0cf50b214901",
								"title":       "Starter Kanban Board",
								"description": "Sample workspace created on first startup.",
								"columnCount": 3,
								"cardCount":   4,
								"createdAt":   "2026-12-20T09:00:00Z",
								"updatedAt":   "2026-12-20T09:00:00Z",
							},
						},
					},
				},
			},
			badRequestSpec("/boards", "VALIDATION_ERROR", "query parameter q exceeds maximum length of 80 characters", "query.q"),
			internalErrorSpec("/boards"),
		),
	}, func(ctx context.Context, input *ListBoardsInput) (*ListBoardsOutput, error) {
		dtos, err := boards.ListBoards(ctx, input.Query)
		if err != nil {
			return nil, toProblemError(ctx, err)
		}
		items := make([]BoardSummaryResponse, 0, len(dtos))
		for _, item := range dtos {
			items = append(items, toBoardSummaryResponse(item))
		}
		return &ListBoardsOutput{Body: ListBoardsBody{Items: items}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "create-board",
		Method:        http.MethodPost,
		Path:          "/boards",
		DefaultStatus: http.StatusCreated,
		Tags:          []string{"Boards"},
		Summary:       "Create a board",
		Description:   "Creates a new board. Set `withDefaultColumns: true` to initialize `To Do`, `In Progress`, and `Done` columns in the same transaction.",
		RequestBody: requestBodyWithExamples(
			"Board creation payload.",
			map[string]*huma.Example{
				"blankBoard": {
					Summary: "Create an empty board",
					Value: map[string]any{
						"title":       "Sprint 24",
						"description": "Tasks for the upcoming release.",
					},
				},
				"starterBoard": {
					Summary: "Create a board with default 3 columns",
					Value: map[string]any{
						"title":              "Product Roadmap",
						"description":        "Starts with To Do, In Progress, and Done.",
						"withDefaultColumns": true,
					},
				},
			},
		),
		Responses: buildResponses(
			api,
			http.StatusCreated,
			"Board created successfully.",
			map[string]*huma.Example{
				"createdBoard": {
					Summary: "Created board detail",
					Value: map[string]any{
						"id":          "7a7f6c9a-9f81-4f88-9b70-0cf50b214901",
						"title":       "Sprint 24",
						"description": "Tasks for the upcoming release.",
						"columns":     []any{},
						"createdAt":   "2026-12-20T09:00:00Z",
						"updatedAt":   "2026-12-20T09:00:00Z",
					},
				},
			},
			badRequestSpec("/boards", "TITLE_REQUIRED", "title must not be empty", "body.title"),
			internalErrorSpec("/boards"),
		),
	}, func(ctx context.Context, input *CreateBoardInput) (*BoardDetailOutput, error) {
		created, err := boards.CreateBoard(ctx, application.CreateBoardInput{
			Title:              input.Body.Title,
			Description:        input.Body.Description,
			WithDefaultColumns: input.Body.WithDefaultColumns,
		})
		if err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &BoardDetailOutput{Body: toBoardDetailResponse(created)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-board",
		Method:      http.MethodGet,
		Path:        "/boards/{boardId}",
		Tags:        []string{"Boards"},
		Summary:     "Get board detail",
		Description: "Returns a single board with all ordered columns and each column's ordered cards.",
		Responses: buildResponses(
			api,
			http.StatusOK,
			"Board detail retrieved successfully.",
			map[string]*huma.Example{
				"boardDetail": {
					Summary: "Board with ordered columns and cards",
					Value: map[string]any{
						"id":          "7a7f6c9a-9f81-4f88-9b70-0cf50b214901",
						"title":       "Product Launch Roadmap",
						"description": "Q1 release milestones.",
						"columns": []map[string]any{
							{
								"id":       "0f6e2b4b-7584-4784-b8f7-10529e312001",
								"boardId":  "7a7f6c9a-9f81-4f88-9b70-0cf50b214901",
								"title":    "To Do",
								"position": 0,
								"cards": []map[string]any{
									{
										"id":          "c1e4a0c3-3be4-4821-8de2-9a21f4318801",
										"columnId":    "0f6e2b4b-7584-4784-b8f7-10529e312001",
										"title":       "Write OpenAPI examples",
										"description": "Cover 200, 201, 204, 400, 404, 409, and 500.",
										"position":    0,
										"createdAt":   "2026-12-20T09:00:00Z",
										"updatedAt":   "2026-12-20T09:00:00Z",
									},
								},
								"createdAt": "2026-12-20T09:00:00Z",
								"updatedAt": "2026-12-20T09:00:00Z",
							},
						},
						"createdAt": "2026-12-20T09:00:00Z",
						"updatedAt": "2026-12-20T09:00:00Z",
					},
				},
			},
			badRequestSpec("/boards/%20", "INVALID_ID", "identifier must not be empty", "path.boardId"),
			notFoundSpec("/boards/missing-board", "BOARD_NOT_FOUND", "board \"missing-board\""),
			internalErrorSpec("/boards/7a7f6c9a-9f81-4f88-9b70-0cf50b214901"),
		),
	}, func(ctx context.Context, input *BoardPathInput) (*BoardDetailOutput, error) {
		detail, err := boards.GetBoardDetail(ctx, input.BoardID)
		if err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &BoardDetailOutput{Body: toBoardDetailResponse(detail)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-board",
		Method:      http.MethodPatch,
		Path:        "/boards/{boardId}",
		Tags:        []string{"Boards"},
		Summary:     "Update a board",
		Description: "Partially updates a board's title and/or description. At least one field must be supplied.",
		RequestBody: requestBodyWithExamples(
			"Fields to update on the board.",
			map[string]*huma.Example{
				"renameBoard": {
					Summary: "Rename board and update description",
					Value: map[string]any{
						"title":       "Sprint 24 (Locked)",
						"description": "Scope finalized for demo.",
					},
				},
			},
		),
		Responses: buildResponses(
			api,
			http.StatusOK,
			"Board updated successfully.",
			map[string]*huma.Example{
				"updatedBoard": {
					Summary: "Updated board",
					Value: map[string]any{
						"id":          "7a7f6c9a-9f81-4f88-9b70-0cf50b214901",
						"title":       "Sprint 24 (Locked)",
						"description": "Scope finalized for demo.",
						"createdAt":   "2026-12-20T09:00:00Z",
						"updatedAt":   "2026-12-20T09:10:00Z",
					},
				},
			},
			badRequestSpec("/boards/7a7f6c9a-9f81-4f88-9b70-0cf50b214901", "EMPTY_PATCH", "at least one field must be provided", "body"),
			notFoundSpec("/boards/missing-board", "BOARD_NOT_FOUND", "board \"missing-board\""),
			internalErrorSpec("/boards/7a7f6c9a-9f81-4f88-9b70-0cf50b214901"),
		),
	}, func(ctx context.Context, input *UpdateBoardInput) (*BoardOutput, error) {
		updated, err := boards.UpdateBoard(ctx, application.UpdateBoardInput{
			BoardID:     input.BoardID,
			Title:       input.Body.Title,
			Description: input.Body.Description,
		})
		if err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &BoardOutput{Body: toBoardResponse(updated)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-board",
		Method:        http.MethodDelete,
		Path:          "/boards/{boardId}",
		DefaultStatus: http.StatusNoContent,
		Tags:          []string{"Boards"},
		Summary:       "Delete a board",
		Description:   "Deletes a board and cascades deletion to all of its columns and cards.",
		Responses: buildResponses(
			api,
			http.StatusNoContent,
			"Board deleted successfully.",
			nil,
			badRequestSpec("/boards/%20", "INVALID_ID", "identifier must not be empty", "path.boardId"),
			notFoundSpec("/boards/missing-board", "BOARD_NOT_FOUND", "board \"missing-board\""),
			internalErrorSpec("/boards/7a7f6c9a-9f81-4f88-9b70-0cf50b214901"),
		),
	}, func(ctx context.Context, input *BoardPathInput) (*EmptyOutput, error) {
		if err := boards.DeleteBoard(ctx, input.BoardID); err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &EmptyOutput{}, nil
	})
}

func registerColumnRoutes(api huma.API, columns *application.ColumnService) {
	huma.Register(api, huma.Operation{
		OperationID:   "create-column",
		Method:        http.MethodPost,
		Path:          "/boards/{boardId}/columns",
		DefaultStatus: http.StatusCreated,
		Tags:          []string{"Columns"},
		Summary:       "Create a column",
		Description:   "Creates a column inside a board. Column titles are case-insensitively unique per board. Omit `position` to append at the right end.",
		RequestBody: requestBodyWithExamples(
			"Column creation payload.",
			map[string]*huma.Example{
				"appendColumn": {
					Summary: "Append a column to the end of the board",
					Value: map[string]any{
						"title": "To Do",
					},
				},
				"insertAtPosition": {
					Summary: "Insert a column at a specific index",
					Value: map[string]any{
						"title":    "In Review",
						"position": 1,
					},
				},
			},
		),
		Responses: buildResponses(
			api,
			http.StatusCreated,
			"Column created successfully.",
			map[string]*huma.Example{
				"createdColumn": {
					Summary: "Created column",
					Value: map[string]any{
						"id":        "0f6e2b4b-7584-4784-b8f7-10529e312001",
						"boardId":   "7a7f6c9a-9f81-4f88-9b70-0cf50b214901",
						"title":     "To Do",
						"position":  0,
						"createdAt": "2026-12-20T09:00:00Z",
						"updatedAt": "2026-12-20T09:00:00Z",
					},
				},
			},
			badRequestSpec("/boards/7a7f6c9a-9f81-4f88-9b70-0cf50b214901/columns", "TITLE_REQUIRED", "title must not be empty", "body.title"),
			notFoundSpec("/boards/missing-board/columns", "BOARD_NOT_FOUND", "board \"missing-board\""),
			conflictSpec(
				"/boards/7a7f6c9a-9f81-4f88-9b70-0cf50b214901/columns",
				"COLUMN_TITLE_CONFLICT",
				"Duplicate column title in the same board",
				"column with title \"To Do\" already exists in this board",
				"body.title",
			),
			internalErrorSpec("/boards/7a7f6c9a-9f81-4f88-9b70-0cf50b214901/columns"),
		),
	}, func(ctx context.Context, input *CreateColumnInput) (*ColumnOutput, error) {
		created, err := columns.CreateColumn(ctx, application.CreateColumnInput{
			BoardID:  input.BoardID,
			Title:    input.Body.Title,
			Position: input.Body.Position,
		})
		if err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &ColumnOutput{Body: toColumnResponse(created)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-column",
		Method:      http.MethodPatch,
		Path:        "/columns/{columnId}",
		Tags:        []string{"Columns"},
		Summary:     "Update or reorder a column",
		Description: "Renames a column and/or changes its zero-based position within the board. Reordering compacts sibling column positions atomically.",
		RequestBody: requestBodyWithExamples(
			"Column fields to update.",
			map[string]*huma.Example{
				"renameAndReorder": {
					Summary: "Rename and move column to index 1",
					Value: map[string]any{
						"title":    "In Progress",
						"position": 1,
					},
				},
			},
		),
		Responses: buildResponses(
			api,
			http.StatusOK,
			"Column updated successfully.",
			map[string]*huma.Example{
				"updatedColumn": {
					Summary: "Updated column",
					Value: map[string]any{
						"id":        "0f6e2b4b-7584-4784-b8f7-10529e312001",
						"boardId":   "7a7f6c9a-9f81-4f88-9b70-0cf50b214901",
						"title":     "In Progress",
						"position":  1,
						"createdAt": "2026-12-20T09:00:00Z",
						"updatedAt": "2026-12-20T09:12:00Z",
					},
				},
			},
			badRequestSpec("/columns/0f6e2b4b-7584-4784-b8f7-10529e312001", "INVALID_POSITION", "position must be greater than or equal to 0", "body.position"),
			notFoundSpec("/columns/missing-column", "COLUMN_NOT_FOUND", "column \"missing-column\""),
			conflictSpec(
				"/columns/0f6e2b4b-7584-4784-b8f7-10529e312001",
				"COLUMN_TITLE_CONFLICT",
				"Duplicate column title in the same board",
				"column with title \"Done\" already exists in this board",
				"body.title",
			),
			internalErrorSpec("/columns/0f6e2b4b-7584-4784-b8f7-10529e312001"),
		),
	}, func(ctx context.Context, input *UpdateColumnInput) (*ColumnOutput, error) {
		updated, err := columns.UpdateColumn(ctx, application.UpdateColumnInput{
			ColumnID: input.ColumnID,
			Title:    input.Body.Title,
			Position: input.Body.Position,
		})
		if err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &ColumnOutput{Body: toColumnResponse(updated)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-column",
		Method:        http.MethodDelete,
		Path:          "/columns/{columnId}",
		DefaultStatus: http.StatusNoContent,
		Tags:          []string{"Columns"},
		Summary:       "Delete a column",
		Description:   "Deletes a column along with all cards inside it, then compacts remaining sibling column positions.",
		Responses: buildResponses(
			api,
			http.StatusNoContent,
			"Column deleted successfully.",
			nil,
			badRequestSpec("/columns/%20", "INVALID_ID", "identifier must not be empty", "path.columnId"),
			notFoundSpec("/columns/missing-column", "COLUMN_NOT_FOUND", "column \"missing-column\""),
			internalErrorSpec("/columns/0f6e2b4b-7584-4784-b8f7-10529e312001"),
		),
	}, func(ctx context.Context, input *ColumnPathInput) (*EmptyOutput, error) {
		if err := columns.DeleteColumn(ctx, input.ColumnID); err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &EmptyOutput{}, nil
	})
}

func registerCardRoutes(api huma.API, cards *application.CardService) {
	huma.Register(api, huma.Operation{
		OperationID:   "create-card",
		Method:        http.MethodPost,
		Path:          "/columns/{columnId}/cards",
		DefaultStatus: http.StatusCreated,
		Tags:          []string{"Cards"},
		Summary:       "Create a card",
		Description:   "Creates a card inside a column. Omit `position` to append at the bottom of the column.",
		RequestBody: requestBodyWithExamples(
			"Card creation payload.",
			map[string]*huma.Example{
				"basicCard": {
					Summary: "Append a card to the column",
					Value: map[string]any{
						"title":       "Build SQLite repository tests",
						"description": "Verify transactional card moves and cascade deletion.",
					},
				},
				"topCard": {
					Summary: "Insert a card at the top of the column",
					Value: map[string]any{
						"title":    "Fix urgent regression",
						"position": 0,
					},
				},
			},
		),
		Responses: buildResponses(
			api,
			http.StatusCreated,
			"Card created successfully.",
			map[string]*huma.Example{
				"createdCard": {
					Summary: "Created card",
					Value: map[string]any{
						"id":          "c1e4a0c3-3be4-4821-8de2-9a21f4318801",
						"columnId":    "0f6e2b4b-7584-4784-b8f7-10529e312001",
						"title":       "Build SQLite repository tests",
						"description": "Verify transactional card moves and cascade deletion.",
						"position":    0,
						"createdAt":   "2026-12-20T09:00:00Z",
						"updatedAt":   "2026-12-20T09:00:00Z",
					},
				},
			},
			badRequestSpec("/columns/0f6e2b4b-7584-4784-b8f7-10529e312001/cards", "TITLE_REQUIRED", "title must not be empty", "body.title"),
			notFoundSpec("/columns/missing-column/cards", "COLUMN_NOT_FOUND", "column \"missing-column\""),
			internalErrorSpec("/columns/0f6e2b4b-7584-4784-b8f7-10529e312001/cards"),
		),
	}, func(ctx context.Context, input *CreateCardInput) (*CardOutput, error) {
		created, err := cards.CreateCard(ctx, application.CreateCardInput{
			ColumnID:    input.ColumnID,
			Title:       input.Body.Title,
			Description: input.Body.Description,
			Position:    input.Body.Position,
		})
		if err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &CardOutput{Body: toCardResponse(created)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-card",
		Method:      http.MethodPatch,
		Path:        "/cards/{cardId}",
		Tags:        []string{"Cards"},
		Summary:     "Update a card",
		Description: "Partially updates a card's title and/or description. Use `POST /cards/{cardId}/move` to change column or position.",
		RequestBody: requestBodyWithExamples(
			"Card fields to update.",
			map[string]*huma.Example{
				"editCard": {
					Summary: "Update title and description",
					Value: map[string]any{
						"title":       "Finalize SQLite repository tests",
						"description": "Added WAL mode and idempotent seed checks.",
					},
				},
			},
		),
		Responses: buildResponses(
			api,
			http.StatusOK,
			"Card updated successfully.",
			map[string]*huma.Example{
				"updatedCard": {
					Summary: "Updated card",
					Value: map[string]any{
						"id":          "c1e4a0c3-3be4-4821-8de2-9a21f4318801",
						"columnId":    "0f6e2b4b-7584-4784-b8f7-10529e312001",
						"title":       "Finalize SQLite repository tests",
						"description": "Added WAL mode and idempotent seed checks.",
						"position":    0,
						"createdAt":   "2026-12-20T09:00:00Z",
						"updatedAt":   "2026-12-20T09:15:00Z",
					},
				},
			},
			badRequestSpec("/cards/c1e4a0c3-3be4-4821-8de2-9a21f4318801", "EMPTY_PATCH", "at least one field must be provided", "body"),
			notFoundSpec("/cards/missing-card", "CARD_NOT_FOUND", "card \"missing-card\""),
			internalErrorSpec("/cards/c1e4a0c3-3be4-4821-8de2-9a21f4318801"),
		),
	}, func(ctx context.Context, input *UpdateCardInput) (*CardOutput, error) {
		updated, err := cards.UpdateCard(ctx, application.UpdateCardInput{
			CardID:      input.CardID,
			Title:       input.Body.Title,
			Description: input.Body.Description,
		})
		if err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &CardOutput{Body: toCardResponse(updated)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "move-card",
		Method:      http.MethodPost,
		Path:        "/cards/{cardId}/move",
		Tags:        []string{"Cards"},
		Summary:     "Move or reorder a card",
		Description: "Moves a card to another column on the same board or reorders it within its current column. Reindexes affected columns atomically and is idempotent when repeated with the same destination.",
		RequestBody: requestBodyWithExamples(
			"Destination column and optional zero-based position.",
			map[string]*huma.Example{
				"moveToTopOfColumn": {
					Summary: "Move card to the top of another column",
					Value: map[string]any{
						"targetColumnId": "88a2e552-c62d-4f66-9214-83bb8f1c0002",
						"position":       0,
					},
				},
				"appendToColumn": {
					Summary: "Append card to the bottom of a column",
					Value: map[string]any{
						"targetColumnId": "88a2e552-c62d-4f66-9214-83bb8f1c0002",
					},
				},
			},
		),
		Responses: buildResponses(
			api,
			http.StatusOK,
			"Card moved successfully.",
			map[string]*huma.Example{
				"movedCard": {
					Summary: "Moved card with new columnId and position",
					Value: map[string]any{
						"id":          "c1e4a0c3-3be4-4821-8de2-9a21f4318801",
						"columnId":    "88a2e552-c62d-4f66-9214-83bb8f1c0002",
						"title":       "Finalize SQLite repository tests",
						"description": "Added WAL mode and idempotent seed checks.",
						"position":    0,
						"createdAt":   "2026-12-20T09:00:00Z",
						"updatedAt":   "2026-12-20T09:20:00Z",
					},
				},
			},
			badRequestSpec("/cards/c1e4a0c3-3be4-4821-8de2-9a21f4318801/move", "INVALID_POSITION", "position must be greater than or equal to 0", "body.position"),
			notFoundSpec("/cards/missing-card/move", "CARD_NOT_FOUND", "card \"missing-card\""),
			conflictSpec(
				"/cards/c1e4a0c3-3be4-4821-8de2-9a21f4318801/move",
				"CROSS_BOARD_MOVE",
				"Target column belongs to a different board",
				"cards can only be moved between columns on the same board",
				"body.targetColumnId",
			),
			internalErrorSpec("/cards/c1e4a0c3-3be4-4821-8de2-9a21f4318801/move"),
		),
	}, func(ctx context.Context, input *MoveCardInput) (*CardOutput, error) {
		moved, err := cards.MoveCard(ctx, application.MoveCardInput{
			CardID:         input.CardID,
			TargetColumnID: input.Body.TargetColumnID,
			Position:       input.Body.Position,
		})
		if err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &CardOutput{Body: toCardResponse(moved)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-card",
		Method:        http.MethodDelete,
		Path:          "/cards/{cardId}",
		DefaultStatus: http.StatusNoContent,
		Tags:          []string{"Cards"},
		Summary:       "Delete a card",
		Description:   "Deletes a card and compacts the positions of remaining cards in its column.",
		Responses: buildResponses(
			api,
			http.StatusNoContent,
			"Card deleted successfully.",
			nil,
			badRequestSpec("/cards/%20", "INVALID_ID", "identifier must not be empty", "path.cardId"),
			notFoundSpec("/cards/missing-card", "CARD_NOT_FOUND", "card \"missing-card\""),
			internalErrorSpec("/cards/c1e4a0c3-3be4-4821-8de2-9a21f4318801"),
		),
	}, func(ctx context.Context, input *CardPathInput) (*EmptyOutput, error) {
		if err := cards.DeleteCard(ctx, input.CardID); err != nil {
			return nil, toProblemError(ctx, err)
		}
		return &EmptyOutput{}, nil
	})
}
