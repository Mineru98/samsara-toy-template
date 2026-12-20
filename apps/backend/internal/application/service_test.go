package application_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/application"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/infrastructure/sqlite"
)

func setupServices(t *testing.T) (*application.BoardService, *application.ColumnService, *application.CardService, func()) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	boardRepo := sqlite.NewBoardRepository(db)
	colRepo := sqlite.NewColumnRepository(db)
	cardRepo := sqlite.NewCardRepository(db)

	return application.NewBoardService(boardRepo, colRepo, cardRepo),
		application.NewColumnService(colRepo),
		application.NewCardService(cardRepo),
		func() { _ = db.Close() }
}

func assertAppError(t *testing.T, err error, wantKind application.ErrorKind, wantCode string) {
	t.Helper()
	var appErr *application.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected *application.AppError, got %T (%v)", err, err)
	}
	if appErr.Kind != wantKind {
		t.Fatalf("expected kind %q, got %q (code=%s msg=%s)", wantKind, appErr.Kind, appErr.Code, appErr.Message)
	}
	if wantCode != "" && appErr.Code != wantCode {
		t.Fatalf("expected code %q, got %q", wantCode, appErr.Code)
	}
}

func TestBoardColumnCardUseCases(t *testing.T) {
	ctx := context.Background()
	boards, cols, cards, cleanup := setupServices(t)
	defer cleanup()

	created, err := boards.CreateBoard(ctx, application.CreateBoardInput{
		Title:              "Engineering",
		Description:        "Sprint tasks",
		WithDefaultColumns: true,
	})
	if err != nil {
		t.Fatalf("create board: %v", err)
	}
	if len(created.Columns) != 3 {
		t.Fatalf("expected 3 default columns, got %d", len(created.Columns))
	}

	todoCol := created.Columns[0]
	doingCol := created.Columns[1]

	c1, err := cards.CreateCard(ctx, application.CreateCardInput{
		ColumnID:    todoCol.ID,
		Title:       "Write tests",
		Description: "Cover move use case",
	})
	if err != nil {
		t.Fatalf("create card: %v", err)
	}

	pos := 0
	moved, err := cards.MoveCard(ctx, application.MoveCardInput{
		CardID:         c1.ID,
		TargetColumnID: doingCol.ID,
		Position:       &pos,
	})
	if err != nil {
		t.Fatalf("move card: %v", err)
	}
	if moved.ColumnID != doingCol.ID || moved.Position != 0 {
		t.Fatalf("unexpected moved card: %+v", moved)
	}

	detail, err := boards.GetBoardDetail(ctx, created.ID)
	if err != nil {
		t.Fatalf("get detail: %v", err)
	}
	if len(detail.Columns[0].Cards) != 0 || len(detail.Columns[1].Cards) != 1 {
		t.Fatalf("unexpected cards distribution: todo=%d doing=%d", len(detail.Columns[0].Cards), len(detail.Columns[1].Cards))
	}

	_, err = cols.CreateColumn(ctx, application.CreateColumnInput{
		BoardID: created.ID,
		Title:   todoCol.Title,
	})
	assertAppError(t, err, application.KindConflict, "COLUMN_TITLE_CONFLICT")

	_, err = boards.GetBoardDetail(ctx, "missing-board")
	assertAppError(t, err, application.KindNotFound, "BOARD_NOT_FOUND")

	neg := -1
	_, err = cards.MoveCard(ctx, application.MoveCardInput{
		CardID:         c1.ID,
		TargetColumnID: doingCol.ID,
		Position:       &neg,
	})
	assertAppError(t, err, application.KindValidation, "INVALID_POSITION")
}
