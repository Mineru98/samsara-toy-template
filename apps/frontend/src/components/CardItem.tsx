import { useState, type FormEvent } from 'react';
import type { Card, ColumnWithCards } from '../api/types';

interface CardItemProps {
  readonly card: Card;
  readonly cardIndex: number;
  readonly totalCardsInColumn: number;
  readonly columnIndex: number;
  readonly columns: readonly ColumnWithCards[];
  readonly isSpotlightCard: boolean;
  readonly busy: boolean;
  readonly onUpdate: (cardId: string, input: { title: string; description: string }) => Promise<boolean>;
  readonly onMove: (cardId: string, targetColumnId: string, position?: number) => Promise<boolean>;
  readonly onDelete: (cardId: string) => Promise<boolean>;
}

export function CardItem({
  card,
  cardIndex,
  totalCardsInColumn,
  columnIndex,
  columns,
  isSpotlightCard,
  busy,
  onUpdate,
  onMove,
  onDelete,
}: CardItemProps) {
  const [editing, setEditing] = useState(false);
  const [title, setTitle] = useState(card.title);
  const [description, setDescription] = useState(card.description);

  const prevColumn = columnIndex > 0 ? columns[columnIndex - 1] : undefined;
  const nextColumn = columnIndex < columns.length - 1 ? columns[columnIndex + 1] : undefined;
  const canMoveUp = cardIndex > 0;
  const canMoveDown = cardIndex < totalCardsInColumn - 1;

  function beginEdit() {
    setTitle(card.title);
    setDescription(card.description);
    setEditing(true);
  }

  async function handleSave(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!title.trim()) {
      return;
    }
    const ok = await onUpdate(card.id, {
      title: title.trim(),
      description: description.trim(),
    });
    if (ok) {
      setEditing(false);
    }
  }

  if (editing) {
    return (
      <article className="kanban-card kanban-card--editing">
        <form className="card-form" onSubmit={(e) => void handleSave(e)}>
          <input
            type="text"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="카드 제목"
            aria-label="카드 제목"
            maxLength={120}
            required
            autoFocus
            disabled={busy}
          />
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="설명 (선택)"
            aria-label="카드 설명"
            maxLength={2000}
            rows={3}
            disabled={busy}
          />
          <div className="card-form__actions">
            <button
              type="submit"
              className="btn btn--primary btn--sm"
              disabled={busy || title.trim() === ''}
            >
              저장
            </button>
            <button
              type="button"
              className="btn btn--ghost btn--sm"
              onClick={() => setEditing(false)}
            >
              취소
            </button>
          </div>
        </form>
      </article>
    );
  }

  return (
    <article
      className="kanban-card"
      data-card-id={card.id}
      data-spotlight={isSpotlightCard ? 'first-card' : undefined}
    >
      <div className="kanban-card__top">
        <h4 className="kanban-card__title">{card.title}</h4>
        <span className="kanban-card__index">#{card.position + 1}</span>
      </div>

      {card.description ? <p className="kanban-card__description">{card.description}</p> : null}

      <div className="kanban-card__controls">
        <div className="btn-group" aria-label="카드 이동">
          {prevColumn ? (
            <button
              type="button"
              className="btn btn--chip"
              title={`${prevColumn.title} 컬럼으로 이동`}
              aria-label={`${card.title} 카드를 ${prevColumn.title} 컬럼으로 이동`}
              disabled={busy}
              onClick={() => void onMove(card.id, prevColumn.id)}
            >
              ← {prevColumn.title}
            </button>
          ) : null}
          {nextColumn ? (
            <button
              type="button"
              className="btn btn--chip"
              title={`${nextColumn.title} 컬럼으로 이동`}
              aria-label={`${card.title} 카드를 ${nextColumn.title} 컬럼으로 이동`}
              disabled={busy}
              onClick={() => void onMove(card.id, nextColumn.id)}
            >
              {nextColumn.title} →
            </button>
          ) : null}
          {canMoveUp ? (
            <button
              type="button"
              className="btn btn--chip"
              title="위로 이동"
              aria-label={`${card.title} 카드 위로 이동`}
              disabled={busy}
              onClick={() => void onMove(card.id, card.columnId, cardIndex - 1)}
            >
              ↑
            </button>
          ) : null}
          {canMoveDown ? (
            <button
              type="button"
              className="btn btn--chip"
              title="아래로 이동"
              aria-label={`${card.title} 카드 아래로 이동`}
              disabled={busy}
              onClick={() => void onMove(card.id, card.columnId, cardIndex + 1)}
            >
              ↓
            </button>
          ) : null}
        </div>

        <div className="kanban-card__footer">
          {columns.length > 1 ? (
            <select
              className="column-select"
              aria-label={`${card.title} 카드 컬럼 선택`}
              value={card.columnId}
              disabled={busy}
              onChange={(e) => {
                if (e.target.value !== card.columnId) {
                  void onMove(card.id, e.target.value);
                }
              }}
            >
              {columns.map((col) => (
                <option key={col.id} value={col.id}>
                  {col.title}
                </option>
              ))}
            </select>
          ) : null}

          <div className="kanban-card__actions">
            <button
              type="button"
              className="btn btn--text"
              disabled={busy}
              onClick={beginEdit}
            >
              수정
            </button>
            <button
              type="button"
              className="btn btn--text btn--danger-text"
              disabled={busy}
              onClick={() => void onDelete(card.id)}
            >
              삭제
            </button>
          </div>
        </div>
      </div>
    </article>
  );
}
