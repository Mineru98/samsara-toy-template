package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/card"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/infrastructure/sqlite"
)

func openTestDB(t *testing.T) (*sqlite.BoardRepository, *sqlite.ColumnRepository, *sqlite.CardRepository, func()) {
	t.Helper()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	return sqlite.NewBoardRepository(db), sqlite.NewColumnRepository(db), sqlite.NewCardRepository(db), func() {
		_ = db.Close()
	}
}

func TestSeedDemoIdempotency(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "seed.db")
	db, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate failed: %v", err)
	}
	if err := sqlite.SeedDemoIfNeeded(ctx, db); err != nil {
		t.Fatalf("first seed failed: %v", err)
	}
	if err := sqlite.SeedDemoIfNeeded(ctx, db); err != nil {
		t.Fatalf("second seed failed: %v", err)
	}

	boardRepo := sqlite.NewBoardRepository(db)
	boards, err := boardRepo.List(ctx, "")
	if err != nil {
		t.Fatalf("list boards: %v", err)
	}
	if len(boards) != 1 || boards[0].ColumnCount != 3 || boards[0].CardCount != 4 {
		t.Fatalf("expected 1 board with 3 columns and 4 cards, got %+v", boards)
	}

	if err := boardRepo.Delete(ctx, boards[0].Board.ID); err != nil {
		t.Fatalf("delete seeded board: %v", err)
	}
	if err := sqlite.SeedDemoIfNeeded(ctx, db); err != nil {
		t.Fatalf("seed after user delete failed: %v", err)
	}
	afterDelete, err := boardRepo.List(ctx, "")
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	if len(afterDelete) != 0 {
		t.Fatalf("expected deleted board not to be recreated on restart, got %d boards", len(afterDelete))
	}
}

func TestBoardColumnCardPersistenceAndOrdering(t *testing.T) {
	ctx := context.Background()
	boardRepo, colRepo, cardRepo, cleanup := openTestDB(t)
	defer cleanup()

	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

	b1, err := board.New("", "Alpha", "Main board", now)
	if err != nil {
		t.Fatalf("new board: %v", err)
	}
	if _, err := boardRepo.Create(ctx, b1, nil); err != nil {
		t.Fatalf("create board: %v", err)
	}

	b2, err := board.New("", "Beta", "", now)
	if err != nil {
		t.Fatalf("new second board: %v", err)
	}
	if _, err := boardRepo.Create(ctx, b2, column.DefaultTitles); err != nil {
		t.Fatalf("create second board with defaults: %v", err)
	}

	colTodo, _ := column.New("", b1.ID, "To Do", 0, now)
	colTodo, err = colRepo.Create(ctx, colTodo, nil)
	if err != nil {
		t.Fatalf("create To Do column: %v", err)
	}

	colDup, _ := column.New("", b1.ID, "to do", 0, now)
	if _, err := colRepo.Create(ctx, colDup, nil); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected case-insensitive column conflict, got %v", err)
	}

	colDone, _ := column.New("", b1.ID, "Done", 0, now)
	colDone, err = colRepo.Create(ctx, colDone, nil)
	if err != nil {
		t.Fatalf("create Done column: %v", err)
	}

	posMid := 1
	colDoing, _ := column.New("", b1.ID, "In Progress", 1, now)
	colDoing, err = colRepo.Create(ctx, colDoing, &posMid)
	if err != nil {
		t.Fatalf("insert middle column: %v", err)
	}

	cols, err := colRepo.ListByBoardID(ctx, b1.ID)
	if err != nil {
		t.Fatalf("list columns: %v", err)
	}
	if len(cols) != 3 || cols[0].Title != "To Do" || cols[1].Title != "In Progress" || cols[2].Title != "Done" {
		t.Fatalf("unexpected column order: %+v", cols)
	}

	c1, _ := card.New("", colTodo.ID, "Card 1", "", 0, now)
	c1, err = cardRepo.Create(ctx, c1, nil)
	if err != nil {
		t.Fatalf("create card 1: %v", err)
	}
	c2, _ := card.New("", colTodo.ID, "Card 2", "", 0, now)
	c2, err = cardRepo.Create(ctx, c2, nil)
	if err != nil {
		t.Fatalf("create card 2: %v", err)
	}
	c3, _ := card.New("", colTodo.ID, "Card 3", "", 0, now)
	c3, err = cardRepo.Create(ctx, c3, nil)
	if err != nil {
		t.Fatalf("create card 3: %v", err)
	}

	posZero := 0
	movedSameCol, err := cardRepo.Move(ctx, c3.ID, colTodo.ID, &posZero, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("reorder within column: %v", err)
	}
	if movedSameCol.Position != 0 {
		t.Fatalf("expected position 0, got %d", movedSameCol.Position)
	}

	todoCards, err := cardRepo.ListByColumnID(ctx, colTodo.ID)
	if err != nil {
		t.Fatalf("list todo cards: %v", err)
	}
	if len(todoCards) != 3 || todoCards[0].ID != c3.ID || todoCards[1].ID != c1.ID || todoCards[2].ID != c2.ID {
		t.Fatalf("unexpected card order after same-column move: %+v", todoCards)
	}

	movedAcross, err := cardRepo.Move(ctx, c1.ID, colDoing.ID, &posZero, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("move across columns: %v", err)
	}
	if movedAcross.ColumnID != colDoing.ID || movedAcross.Position != 0 {
		t.Fatalf("unexpected card after cross-column move: %+v", movedAcross)
	}

	todoAfterMove, _ := cardRepo.ListByColumnID(ctx, colTodo.ID)
	if len(todoAfterMove) != 2 || todoAfterMove[0].Position != 0 || todoAfterMove[1].Position != 1 {
		t.Fatalf("expected compacted positions in source column, got %+v", todoAfterMove)
	}

	b2Cols, _ := colRepo.ListByBoardID(ctx, b2.ID)
	if _, err := cardRepo.Move(ctx, c1.ID, b2Cols[0].ID, nil, now.Add(3*time.Minute)); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict on cross-board move, got %v", err)
	}

	if err := boardRepo.Delete(ctx, b1.ID); err != nil {
		t.Fatalf("delete board 1: %v", err)
	}
	if _, err := cardRepo.GetByID(ctx, c1.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected cascaded card delete, got %v", err)
	}
}
