package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

type ColumnRepository struct {
	db *sql.DB
}

func NewColumnRepository(db *sql.DB) *ColumnRepository {
	return &ColumnRepository{db: db}
}

func (r *ColumnRepository) ListByBoardID(ctx context.Context, boardID board.ID) ([]column.Column, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, board_id, title, position, created_at, updated_at
		 FROM columns
		 WHERE board_id = ?
		 ORDER BY position ASC, created_at ASC`,
		boardID.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("list columns for board %q: %w", boardID, err)
	}
	defer rows.Close()

	columns := make([]column.Column, 0)
	for rows.Next() {
		var row columnRow
		if err := rows.Scan(
			&row.id,
			&row.boardID,
			&row.title,
			&row.position,
			&row.createdAt,
			&row.updatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan column: %w", err)
		}
		entity, err := row.toDomain()
		if err != nil {
			return nil, err
		}
		columns = append(columns, entity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate columns: %w", err)
	}
	return columns, nil
}

func (r *ColumnRepository) GetByID(ctx context.Context, id column.ID) (column.Column, error) {
	var row columnRow
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, board_id, title, position, created_at, updated_at FROM columns WHERE id = ?`,
		id.String(),
	).Scan(&row.id, &row.boardID, &row.title, &row.position, &row.createdAt, &row.updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return column.Column{}, domain.NotFoundError("COLUMN_NOT_FOUND", fmt.Sprintf("column %q was not found", id))
	}
	if err != nil {
		return column.Column{}, fmt.Errorf("get column %q: %w", id, err)
	}
	return row.toDomain()
}

func (r *ColumnRepository) Create(ctx context.Context, c column.Column, requestedPosition *int) (column.Column, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return column.Column{}, fmt.Errorf("begin create column tx: %w", err)
	}
	defer tx.Rollback()

	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM boards WHERE id = ?`, c.BoardID.String()).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return column.Column{}, domain.NotFoundError("BOARD_NOT_FOUND", fmt.Sprintf("board %q was not found", c.BoardID))
	}
	if err != nil {
		return column.Column{}, fmt.Errorf("verify board exists: %w", err)
	}

	existingIDs, err := listColumnIDsTx(ctx, tx, c.BoardID)
	if err != nil {
		return column.Column{}, err
	}

	targetPos := clampIndex(requestedPosition, len(existingIDs))
	c.Position = targetPos

	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO columns (id, board_id, title, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		c.ID.String(),
		c.BoardID.String(),
		c.Title,
		c.Position,
		formatTime(c.CreatedAt),
		formatTime(c.UpdatedAt),
	); err != nil {
		if isUniqueConstraintError(err) {
			return column.Column{}, domain.ConflictError(
				"COLUMN_TITLE_CONFLICT",
				"title",
				fmt.Sprintf("column with title %q already exists in this board", c.Title),
			)
		}
		return column.Column{}, fmt.Errorf("insert column: %w", err)
	}

	orderedIDs := insertAt(existingIDs, targetPos, c.ID.String())
	if err := reindexColumnsTx(ctx, tx, orderedIDs); err != nil {
		return column.Column{}, err
	}

	if err := tx.Commit(); err != nil {
		return column.Column{}, fmt.Errorf("commit create column tx: %w", err)
	}
	return c, nil
}

func (r *ColumnRepository) Update(ctx context.Context, c column.Column, reposition bool) (column.Column, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return column.Column{}, fmt.Errorf("begin update column tx: %w", err)
	}
	defer tx.Rollback()

	var boardID string
	err = tx.QueryRowContext(ctx, `SELECT board_id FROM columns WHERE id = ?`, c.ID.String()).Scan(&boardID)
	if errors.Is(err, sql.ErrNoRows) {
		return column.Column{}, domain.NotFoundError("COLUMN_NOT_FOUND", fmt.Sprintf("column %q was not found", c.ID))
	}
	if err != nil {
		return column.Column{}, fmt.Errorf("load column board id: %w", err)
	}

	if _, err := tx.ExecContext(
		ctx,
		`UPDATE columns SET title = ?, updated_at = ? WHERE id = ?`,
		c.Title,
		formatTime(c.UpdatedAt),
		c.ID.String(),
	); err != nil {
		if isUniqueConstraintError(err) {
			return column.Column{}, domain.ConflictError(
				"COLUMN_TITLE_CONFLICT",
				"title",
				fmt.Sprintf("column with title %q already exists in this board", c.Title),
			)
		}
		return column.Column{}, fmt.Errorf("update column %q: %w", c.ID, err)
	}

	if reposition {
		existingIDs, err := listColumnIDsTx(ctx, tx, board.ID(boardID))
		if err != nil {
			return column.Column{}, err
		}
		withoutSelf := removeItem(existingIDs, c.ID.String())
		requested := c.Position
		targetPos := clampIndex(&requested, len(withoutSelf))
		orderedIDs := insertAt(withoutSelf, targetPos, c.ID.String())
		if err := reindexColumnsTx(ctx, tx, orderedIDs); err != nil {
			return column.Column{}, err
		}
		c.Position = targetPos
	}

	if err := tx.Commit(); err != nil {
		return column.Column{}, fmt.Errorf("commit update column tx: %w", err)
	}
	return c, nil
}

func (r *ColumnRepository) Delete(ctx context.Context, id column.ID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete column tx: %w", err)
	}
	defer tx.Rollback()

	var boardID string
	err = tx.QueryRowContext(ctx, `SELECT board_id FROM columns WHERE id = ?`, id.String()).Scan(&boardID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NotFoundError("COLUMN_NOT_FOUND", fmt.Sprintf("column %q was not found", id))
	}
	if err != nil {
		return fmt.Errorf("load column for delete: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM columns WHERE id = ?`, id.String()); err != nil {
		return fmt.Errorf("delete column %q: %w", id, err)
	}

	remainingIDs, err := listColumnIDsTx(ctx, tx, board.ID(boardID))
	if err != nil {
		return err
	}
	if err := reindexColumnsTx(ctx, tx, remainingIDs); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete column tx: %w", err)
	}
	return nil
}

func listColumnIDsTx(ctx context.Context, tx *sql.Tx, boardID board.ID) ([]string, error) {
	rows, err := tx.QueryContext(
		ctx,
		`SELECT id FROM columns WHERE board_id = ? ORDER BY position ASC, created_at ASC`,
		boardID.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("list column ids: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan column id: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate column ids: %w", err)
	}
	return ids, nil
}

func reindexColumnsTx(ctx context.Context, tx *sql.Tx, orderedIDs []string) error {
	for idx, id := range orderedIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE columns SET position = ? WHERE id = ?`, idx, id); err != nil {
			return fmt.Errorf("reindex column %q: %w", id, err)
		}
	}
	return nil
}
