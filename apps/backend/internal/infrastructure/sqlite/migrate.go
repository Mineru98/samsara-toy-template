package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/card"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS schema_meta (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS boards (
	id          TEXT PRIMARY KEY,
	title       TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS columns (
	id          TEXT PRIMARY KEY,
	board_id    TEXT NOT NULL,
	title       TEXT NOT NULL,
	position    INTEGER NOT NULL CHECK (position >= 0),
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL,
	FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_columns_board_title_unique
	ON columns(board_id, lower(title));

CREATE INDEX IF NOT EXISTS idx_columns_board_position
	ON columns(board_id, position);

CREATE TABLE IF NOT EXISTS cards (
	id          TEXT PRIMARY KEY,
	column_id   TEXT NOT NULL,
	title       TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	position    INTEGER NOT NULL CHECK (position >= 0),
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL,
	FOREIGN KEY (column_id) REFERENCES columns(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_cards_column_position
	ON cards(column_id, position);
`

func Migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return fmt.Errorf("run sqlite migrations: %w", err)
	}
	return nil
}

func SeedDemoIfNeeded(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed tx: %w", err)
	}
	defer tx.Rollback()

	var seeded string
	err = tx.QueryRowContext(ctx, `SELECT value FROM schema_meta WHERE key = 'demo_seeded'`).Scan(&seeded)
	if err == nil && seeded == "1" {
		return nil
	}
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("check demo seed flag: %w", err)
	}

	var existingBoards int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM boards`).Scan(&existingBoards); err != nil {
		return fmt.Errorf("count existing boards: %w", err)
	}
	if existingBoards > 0 {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT OR REPLACE INTO schema_meta (key, value) VALUES ('demo_seeded', '1')`,
		); err != nil {
			return fmt.Errorf("mark demo seed flag: %w", err)
		}
		return tx.Commit()
	}

	now := time.Now().UTC()
	ts := formatTime(now)

	boardID := board.NewID()
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO boards (id, title, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		boardID.String(),
		"Starter Kanban Board",
		"Sample workspace created on first startup. Edit, move, or delete any card.",
		ts,
		ts,
	); err != nil {
		return fmt.Errorf("seed board: %w", err)
	}

	columnIDs := make([]column.ID, len(column.DefaultTitles))
	for idx, title := range column.DefaultTitles {
		colID := column.NewID()
		columnIDs[idx] = colID
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO columns (id, board_id, title, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			colID.String(),
			boardID.String(),
			title,
			idx,
			ts,
			ts,
		); err != nil {
			return fmt.Errorf("seed column %q: %w", title, err)
		}
	}

	seedCards := []struct {
		columnIdx   int
		title       string
		description string
		position    int
	}{
		{
			columnIdx:   0,
			title:       "Explore OpenAPI docs at /docs",
			description: "Inspect Huma-generated schemas, examples, and RFC 9457 Problem Details responses.",
			position:    0,
		},
		{
			columnIdx:   0,
			title:       "Trace domain to SQLite boundaries",
			description: "Read internal/domain, internal/application, internal/infrastructure/sqlite, and internal/interfaces/http.",
			position:    1,
		},
		{
			columnIdx:   1,
			title:       "Move cards across columns",
			description: "Use the left/right move buttons or POST /cards/{cardId}/move to verify transactional reordering.",
			position:    0,
		},
		{
			columnIdx:   2,
			title:       "Initialize SQLite WAL schema",
			description: "Automatic table creation and foreign key cascade deletes run on server boot.",
			position:    0,
		},
	}

	for _, item := range seedCards {
		cardID := card.ID(domain.NewUUID())
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO cards (id, column_id, title, description, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			cardID.String(),
			columnIDs[item.columnIdx].String(),
			item.title,
			item.description,
			item.position,
			ts,
			ts,
		); err != nil {
			return fmt.Errorf("seed card %q: %w", item.title, err)
		}
	}

	if _, err := tx.ExecContext(
		ctx,
		`INSERT OR REPLACE INTO schema_meta (key, value) VALUES ('demo_seeded', '1')`,
	); err != nil {
		return fmt.Errorf("record demo_seeded marker: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed tx: %w", err)
	}
	return nil
}
