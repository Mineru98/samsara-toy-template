package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/card"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) ListByBoardID(ctx context.Context, boardID board.ID) ([]card.Card, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT k.id, k.column_id, k.title, k.description, k.position, k.created_at, k.updated_at
		 FROM cards k
		 INNER JOIN columns c ON c.id = k.column_id
		 WHERE c.board_id = ?
		 ORDER BY c.position ASC, k.position ASC, k.created_at ASC`,
		boardID.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("list cards for board %q: %w", boardID, err)
	}
	defer rows.Close()

	return scanCards(rows)
}

func (r *CardRepository) ListByColumnID(ctx context.Context, columnID column.ID) ([]card.Card, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, column_id, title, description, position, created_at, updated_at
		 FROM cards
		 WHERE column_id = ?
		 ORDER BY position ASC, created_at ASC`,
		columnID.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("list cards for column %q: %w", columnID, err)
	}
	defer rows.Close()

	return scanCards(rows)
}

func (r *CardRepository) GetByID(ctx context.Context, id card.ID) (card.Card, error) {
	var row cardRow
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, column_id, title, description, position, created_at, updated_at FROM cards WHERE id = ?`,
		id.String(),
	).Scan(&row.id, &row.columnID, &row.title, &row.description, &row.position, &row.createdAt, &row.updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return card.Card{}, domain.NotFoundError("CARD_NOT_FOUND", fmt.Sprintf("card %q was not found", id))
	}
	if err != nil {
		return card.Card{}, fmt.Errorf("get card %q: %w", id, err)
	}
	return row.toDomain()
}

func (r *CardRepository) Create(ctx context.Context, c card.Card, requestedPosition *int) (card.Card, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return card.Card{}, fmt.Errorf("begin create card tx: %w", err)
	}
	defer tx.Rollback()

	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM columns WHERE id = ?`, c.ColumnID.String()).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return card.Card{}, domain.NotFoundError("COLUMN_NOT_FOUND", fmt.Sprintf("column %q was not found", c.ColumnID))
	}
	if err != nil {
		return card.Card{}, fmt.Errorf("verify column exists: %w", err)
	}

	existingIDs, err := listCardIDsTx(ctx, tx, c.ColumnID)
	if err != nil {
		return card.Card{}, err
	}

	targetPos := clampIndex(requestedPosition, len(existingIDs))
	c.Position = targetPos

	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO cards (id, column_id, title, description, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.ID.String(),
		c.ColumnID.String(),
		c.Title,
		c.Description,
		c.Position,
		formatTime(c.CreatedAt),
		formatTime(c.UpdatedAt),
	); err != nil {
		return card.Card{}, fmt.Errorf("insert card: %w", err)
	}

	orderedIDs := insertAt(existingIDs, targetPos, c.ID.String())
	if err := reindexCardsTx(ctx, tx, orderedIDs); err != nil {
		return card.Card{}, err
	}

	if err := tx.Commit(); err != nil {
		return card.Card{}, fmt.Errorf("commit create card tx: %w", err)
	}
	return c, nil
}

func (r *CardRepository) Update(ctx context.Context, c card.Card) (card.Card, error) {
	res, err := r.db.ExecContext(
		ctx,
		`UPDATE cards SET title = ?, description = ?, updated_at = ? WHERE id = ?`,
		c.Title,
		c.Description,
		formatTime(c.UpdatedAt),
		c.ID.String(),
	)
	if err != nil {
		return card.Card{}, fmt.Errorf("update card %q: %w", c.ID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return card.Card{}, fmt.Errorf("check updated card rows: %w", err)
	}
	if affected == 0 {
		return card.Card{}, domain.NotFoundError("CARD_NOT_FOUND", fmt.Sprintf("card %q was not found", c.ID))
	}
	return c, nil
}

func (r *CardRepository) Move(
	ctx context.Context,
	id card.ID,
	targetColumnID column.ID,
	requestedPosition *int,
	now time.Time,
) (card.Card, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return card.Card{}, fmt.Errorf("begin move card tx: %w", err)
	}
	defer tx.Rollback()

	var row cardRow
	err = tx.QueryRowContext(
		ctx,
		`SELECT id, column_id, title, description, position, created_at, updated_at FROM cards WHERE id = ?`,
		id.String(),
	).Scan(&row.id, &row.columnID, &row.title, &row.description, &row.position, &row.createdAt, &row.updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return card.Card{}, domain.NotFoundError("CARD_NOT_FOUND", fmt.Sprintf("card %q was not found", id))
	}
	if err != nil {
		return card.Card{}, fmt.Errorf("load card for move: %w", err)
	}

	sourceColumnID := column.ID(row.columnID)

	var sourceBoardID string
	if err := tx.QueryRowContext(ctx, `SELECT board_id FROM columns WHERE id = ?`, sourceColumnID.String()).Scan(&sourceBoardID); err != nil {
		return card.Card{}, fmt.Errorf("load source column board: %w", err)
	}

	var targetBoardID string
	err = tx.QueryRowContext(ctx, `SELECT board_id FROM columns WHERE id = ?`, targetColumnID.String()).Scan(&targetBoardID)
	if errors.Is(err, sql.ErrNoRows) {
		return card.Card{}, domain.NotFoundError("COLUMN_NOT_FOUND", fmt.Sprintf("target column %q was not found", targetColumnID))
	}
	if err != nil {
		return card.Card{}, fmt.Errorf("load target column board: %w", err)
	}

	if sourceBoardID != targetBoardID {
		return card.Card{}, domain.ConflictError(
			"CROSS_BOARD_MOVE",
			"targetColumnId",
			"cards can only be moved between columns on the same board",
		)
	}

	ts := now.UTC()
	var finalPos int

	if sourceColumnID == targetColumnID {
		existingIDs, err := listCardIDsTx(ctx, tx, sourceColumnID)
		if err != nil {
			return card.Card{}, err
		}
		withoutSelf := removeItem(existingIDs, id.String())
		finalPos = clampIndex(requestedPosition, len(withoutSelf))
		orderedIDs := insertAt(withoutSelf, finalPos, id.String())
		if err := reindexCardsTx(ctx, tx, orderedIDs); err != nil {
			return card.Card{}, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE cards SET updated_at = ? WHERE id = ?`, formatTime(ts), id.String()); err != nil {
			return card.Card{}, fmt.Errorf("update moved card timestamp: %w", err)
		}
	} else {
		sourceIDs, err := listCardIDsTx(ctx, tx, sourceColumnID)
		if err != nil {
			return card.Card{}, err
		}
		compactedSource := removeItem(sourceIDs, id.String())

		targetIDs, err := listCardIDsTx(ctx, tx, targetColumnID)
		if err != nil {
			return card.Card{}, err
		}
		finalPos = clampIndex(requestedPosition, len(targetIDs))

		if _, err := tx.ExecContext(
			ctx,
			`UPDATE cards SET column_id = ?, position = ?, updated_at = ? WHERE id = ?`,
			targetColumnID.String(),
			finalPos,
			formatTime(ts),
			id.String(),
		); err != nil {
			return card.Card{}, fmt.Errorf("update moved card column: %w", err)
		}

		if err := reindexCardsTx(ctx, tx, compactedSource); err != nil {
			return card.Card{}, err
		}
		orderedTarget := insertAt(targetIDs, finalPos, id.String())
		if err := reindexCardsTx(ctx, tx, orderedTarget); err != nil {
			return card.Card{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return card.Card{}, fmt.Errorf("commit move card tx: %w", err)
	}

	moved, err := row.toDomain()
	if err != nil {
		return card.Card{}, err
	}
	moved.ColumnID = targetColumnID
	moved.Position = finalPos
	moved.UpdatedAt = ts
	return moved, nil
}

func (r *CardRepository) Delete(ctx context.Context, id card.ID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete card tx: %w", err)
	}
	defer tx.Rollback()

	var columnID string
	err = tx.QueryRowContext(ctx, `SELECT column_id FROM cards WHERE id = ?`, id.String()).Scan(&columnID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NotFoundError("CARD_NOT_FOUND", fmt.Sprintf("card %q was not found", id))
	}
	if err != nil {
		return fmt.Errorf("load card for delete: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM cards WHERE id = ?`, id.String()); err != nil {
		return fmt.Errorf("delete card %q: %w", id, err)
	}

	remainingIDs, err := listCardIDsTx(ctx, tx, column.ID(columnID))
	if err != nil {
		return err
	}
	if err := reindexCardsTx(ctx, tx, remainingIDs); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete card tx: %w", err)
	}
	return nil
}

func scanCards(rows *sql.Rows) ([]card.Card, error) {
	cards := make([]card.Card, 0)
	for rows.Next() {
		var row cardRow
		if err := rows.Scan(
			&row.id,
			&row.columnID,
			&row.title,
			&row.description,
			&row.position,
			&row.createdAt,
			&row.updatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan card: %w", err)
		}
		entity, err := row.toDomain()
		if err != nil {
			return nil, err
		}
		cards = append(cards, entity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cards: %w", err)
	}
	return cards, nil
}

func listCardIDsTx(ctx context.Context, tx *sql.Tx, columnID column.ID) ([]string, error) {
	rows, err := tx.QueryContext(
		ctx,
		`SELECT id FROM cards WHERE column_id = ? ORDER BY position ASC, created_at ASC`,
		columnID.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("list card ids: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan card id: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate card ids: %w", err)
	}
	return ids, nil
}

func reindexCardsTx(ctx context.Context, tx *sql.Tx, orderedIDs []string) error {
	for idx, id := range orderedIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE cards SET position = ? WHERE id = ?`, idx, id); err != nil {
			return fmt.Errorf("reindex card %q: %w", id, err)
		}
	}
	return nil
}
