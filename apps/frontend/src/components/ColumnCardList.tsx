import { useState, type FormEvent } from 'react';
import type { ColumnWithCards } from '../api/types';
import { CardItem } from './CardItem';
import { CreateCardForm } from './CreateCardForm';

interface ColumnCardListProps {
  readonly column: ColumnWithCards;
  readonly columnIndex: number;
  readonly columns: readonly ColumnWithCards[];
  readonly isFirstColumn: boolean;
  readonly spotlightCardId?: string;
  readonly busy: boolean;
  readonly onRenameColumn: (columnId: string, title: string) => Promise<boolean>;
  readonly onReorderColumn: (columnId: string, position: number) => Promise<boolean>;
  readonly onDeleteColumn: (columnId: string) => Promise<boolean>;
  readonly onCreateCard: (columnId: string, input: { title: string; description: string }) => Promise<boolean>;
  readonly onUpdateCard: (cardId: string, input: { title: string; description: string }) => Promise<boolean>;
  readonly onMoveCard: (cardId: string, targetColumnId: string, position?: number) => Promise<boolean>;
  readonly onDeleteCard: (cardId: string) => Promise<boolean>;
}

function accentClassForTitle(title: string): string {
  const normalized = title.trim().toLowerCase();
  if (normalized === '할 일' || normalized === '대기' || normalized === 'to do' || normalized === 'todo') {
    return 'kanban-column--todo';
  }
  if (
    normalized === '진행 중' ||
    normalized === '진행중' ||
    normalized === '작업 중' ||
    normalized === 'in progress' ||
    normalized === 'doing'
  ) {
    return 'kanban-column--progress';
  }
  if (normalized === '완료' || normalized === 'done' || normalized === 'completed') {
    return 'kanban-column--done';
  }
  return 'kanban-column--custom';
}

export function ColumnCardList({
  column,
  columnIndex,
  columns,
  isFirstColumn,
  spotlightCardId,
  busy,
  onRenameColumn,
  onReorderColumn,
  onDeleteColumn,
  onCreateCard,
  onUpdateCard,
  onMoveCard,
  onDeleteCard,
}: ColumnCardListProps) {
  const [renaming, setRenaming] = useState(false);
  const [nextTitle, setNextTitle] = useState(column.title);

  async function handleRename(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!nextTitle.trim()) {
      return;
    }
    const ok = await onRenameColumn(column.id, nextTitle.trim());
    if (ok) {
      setRenaming(false);
    }
  }

  return (
    <section
      className={`kanban-column ${accentClassForTitle(column.title)}`}
      aria-label={`${column.title} 컬럼`}
      data-column-id={column.id}
    >
      <header
        className="kanban-column__header"
        data-spotlight={isFirstColumn ? 'column-header' : undefined}
      >
        {renaming ? (
          <form className="inline-rename" onSubmit={(e) => void handleRename(e)}>
            <input
              type="text"
              value={nextTitle}
              onChange={(e) => setNextTitle(e.target.value)}
              aria-label="컬럼 이름"
              maxLength={60}
              required
              autoFocus
              disabled={busy}
            />
            <button
              type="submit"
              className="btn btn--primary btn--xs"
              disabled={busy || !nextTitle.trim()}
            >
              저장
            </button>
            <button
              type="button"
              className="btn btn--ghost btn--xs"
              onClick={() => {
                setNextTitle(column.title);
                setRenaming(false);
              }}
            >
              취소
            </button>
          </form>
        ) : (
          <>
            <div className="kanban-column__title-row">
              <h3>{column.title}</h3>
              <span className="pill">{column.cards.length}</span>
            </div>
            <div className="kanban-column__tools">
              {columnIndex > 0 ? (
                <button
                  type="button"
                  className="btn-icon"
                  title="왼쪽으로 이동"
                  aria-label={`${column.title} 컬럼 왼쪽으로 이동`}
                  disabled={busy}
                  onClick={() => void onReorderColumn(column.id, columnIndex - 1)}
                >
                  ←
                </button>
              ) : null}
              {columnIndex < columns.length - 1 ? (
                <button
                  type="button"
                  className="btn-icon"
                  title="오른쪽으로 이동"
                  aria-label={`${column.title} 컬럼 오른쪽으로 이동`}
                  disabled={busy}
                  onClick={() => void onReorderColumn(column.id, columnIndex + 1)}
                >
                  →
                </button>
              ) : null}
              <button
                type="button"
                className="btn-icon"
                title="이름 수정"
                aria-label={`${column.title} 컬럼 이름 수정`}
                disabled={busy}
                onClick={() => {
                  setNextTitle(column.title);
                  setRenaming(true);
                }}
              >
                ✎
              </button>
              <button
                type="button"
                className="btn-icon btn-icon--danger"
                title="컬럼 삭제"
                aria-label={`${column.title} 컬럼 삭제`}
                disabled={busy}
                onClick={() => void onDeleteColumn(column.id)}
              >
                ×
              </button>
            </div>
          </>
        )}
      </header>

      <div className="kanban-column__cards">
        {column.cards.length === 0 ? (
          <p className="column-empty">아직 카드가 없습니다</p>
        ) : (
          column.cards.map((card, cardIndex) => (
            <CardItem
              key={card.id}
              card={card}
              cardIndex={cardIndex}
              totalCardsInColumn={column.cards.length}
              columnIndex={columnIndex}
              columns={columns}
              isSpotlightCard={card.id === spotlightCardId}
              busy={busy}
              onUpdate={onUpdateCard}
              onMove={onMoveCard}
              onDelete={onDeleteCard}
            />
          ))
        )}
      </div>

      <footer className="kanban-column__footer">
        <CreateCardForm
          columnTitle={column.title}
          spotlightTarget={isFirstColumn ? 'add-card' : undefined}
          busy={busy}
          onCreate={(input) => onCreateCard(column.id, input)}
        />
      </footer>
    </section>
  );
}
