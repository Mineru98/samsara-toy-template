package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/board"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/domain/column"
)

type BoardRepository struct {
	db *sql.DB
}

func NewBoardRepository(db *sql.DB) *BoardRepository {
	return &BoardRepository{db: db}
}

func (r *BoardRepository) List(ctx context.Context, query string) ([]board.Summary, error) {
	trimmed := strings.TrimSpace(query)
	args := []any{}
	whereClause := ""
	if trimmed != "" {
		whereClause = "WHERE lower(b.title) LIKE ? OR lower(b.description) LIKE ?"
		pattern := "%" + strings.ToLower(trimmed) + "%"
		args = append(args, pattern, pattern)
	}

	sqlQuery := fmt.Sprintf(`
		SELECT
			b.id,
			b.title,
			b.description,
			b.created_at,
			b.updated_at,
			COUNT(DISTINCT c.id) AS column_count,
			COUNT(DISTINCT k.id) AS card_count
		FROM boards b
		LEFT JOIN columns c ON c.board_id = b.id
		LEFT JOIN cards k ON k.column_id = c.id
		%s
		GROUP BY b.id
		ORDER BY b.created_at ASC, b.id ASC
	`, whereClause)

	rows, err := r.db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list boards: %w", err)
	}
	defer rows.Close()

	summaries := make([]board.Summary, 0)
	for rows.Next() {
		var row boardRow
		var colCount int
		var cardCount int
		if err := rows.Scan(
			&row.id,
			&row.title,
			&row.description,
			&row.createdAt,
			&row.updatedAt,
			&colCount,
			&cardCount,
		); err != nil {
			return nil, fmt.Errorf("scan board summary: %w", err)
		}
		entity, err := row.toDomain()
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, board.Summary{
			Board:       entity,
			ColumnCount: colCount,
			CardCount:   cardCount,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate boards: %w", err)
	}

	return summaries, nil
}

func (r *BoardRepository) GetByID(ctx context.Context, id board.ID) (board.Board, error) {
	var row boardRow
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, title, description, created_at, updated_at FROM boards WHERE id = ?`,
		id.String(),
	).Scan(&row.id, &row.title, &row.description, &row.createdAt, &row.updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return board.Board{}, domain.NotFoundError("BOARD_NOT_FOUND", fmt.Sprintf("board %q was not found", id))
	}
	if err != nil {
		return board.Board{}, fmt.Errorf("get board %q: %w", id, err)
	}
	return row.toDomain()
}

func (r *BoardRepository) Create(ctx context.Context, b board.Board, defaultColumnTitles []string) (board.Board, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return board.Board{}, fmt.Errorf("begin create board tx: %w", err)
	}
	defer tx.Rollback()

	createdAt := formatTime(b.CreatedAt)
	updatedAt := formatTime(b.UpdatedAt)

	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO boards (id, title, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		b.ID.String(),
		b.Title,
		b.Description,
		createdAt,
		updatedAt,
	); err != nil {
		return board.Board{}, fmt.Errorf("insert board: %w", err)
	}

	for idx, title := range defaultColumnTitles {
		colID := column.NewID()
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO columns (id, board_id, title, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			colID.String(),
			b.ID.String(),
			title,
			idx,
			createdAt,
			updatedAt,
		); err != nil {
			return board.Board{}, fmt.Errorf("insert default column %q: %w", title, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return board.Board{}, fmt.Errorf("commit create board tx: %w", err)
	}
	return b, nil
}

func (r *BoardRepository) Update(ctx context.Context, b board.Board) (board.Board, error) {
	res, err := r.db.ExecContext(
		ctx,
		`UPDATE boards SET title = ?, description = ?, updated_at = ? WHERE id = ?`,
		b.Title,
		b.Description,
		formatTime(b.UpdatedAt),
		b.ID.String(),
	)
	if err != nil {
		return board.Board{}, fmt.Errorf("update board %q: %w", b.ID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return board.Board{}, fmt.Errorf("check updated board rows: %w", err)
	}
	if affected == 0 {
		return board.Board{}, domain.NotFoundError("BOARD_NOT_FOUND", fmt.Sprintf("board %q was not found", b.ID))
	}
	return b, nil
}

func (r *BoardRepository) Delete(ctx context.Context, id board.ID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM boards WHERE id = ?`, id.String())
	if err != nil {
		return fmt.Errorf("delete board %q: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted board rows: %w", err)
	}
	if affected == 0 {
		return domain.NotFoundError("BOARD_NOT_FOUND", fmt.Sprintf("board %q was not found", id))
	}
	return nil
}
