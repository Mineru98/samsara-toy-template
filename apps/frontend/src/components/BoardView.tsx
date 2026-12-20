import { useState, type FormEvent } from 'react';
import type { BoardDetail } from '../api/types';
import { ColumnCardList } from './ColumnCardList';

interface BoardViewProps {
  readonly board: BoardDetail;
  readonly busy: boolean;
  readonly onRefresh: () => Promise<void>;
  readonly onCreateColumn: (boardId: string, title: string) => Promise<boolean>;
  readonly onRenameColumn: (columnId: string, title: string) => Promise<boolean>;
  readonly onReorderColumn: (columnId: string, position: number) => Promise<boolean>;
  readonly onDeleteColumn: (columnId: string) => Promise<boolean>;
  readonly onCreateCard: (columnId: string, input: { title: string; description: string }) => Promise<boolean>;
  readonly onUpdateCard: (cardId: string, input: { title: string; description: string }) => Promise<boolean>;
  readonly onMoveCard: (cardId: string, targetColumnId: string, position?: number) => Promise<boolean>;
  readonly onDeleteCard: (cardId: string) => Promise<boolean>;
}

export function BoardView({
  board,
  busy,
  onRefresh,
  onCreateColumn,
  onRenameColumn,
  onReorderColumn,
  onDeleteColumn,
  onCreateCard,
  onUpdateCard,
  onMoveCard,
  onDeleteCard,
}: BoardViewProps) {
  const [newColumnTitle, setNewColumnTitle] = useState('');
  const totalCards = board.columns.reduce((sum, col) => sum + col.cards.length, 0);
  const firstCardId = board.columns.find((col) => col.cards.length > 0)?.cards[0]?.id;

  async function handleAddColumn(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!newColumnTitle.trim()) {
      return;
    }
    const ok = await onCreateColumn(board.id, newColumnTitle.trim());
    if (ok) {
      setNewColumnTitle('');
    }
  }

  return (
    <main className="board-shell">
      <section className="board-meta">
        <div>
          <h2 className="board-meta__title">{board.title}</h2>
          {board.description ? <p className="board-meta__desc">{board.description}</p> : null}
        </div>
        <div className="board-meta__stats">
          <span className="stat-chip">컬럼 {board.columns.length}개</span>
          <span className="stat-chip">카드 {totalCards}개</span>
          <button
            type="button"
            className="btn btn--ghost btn--sm"
            onClick={() => void onRefresh()}
            disabled={busy}
          >
            새로고침
          </button>
        </div>
      </section>

      <div className="board-columns">
        {board.columns.map((column, index) => (
          <ColumnCardList
            key={column.id}
            column={column}
            columnIndex={index}
            columns={board.columns}
            isFirstColumn={index === 0}
            spotlightCardId={firstCardId}
            busy={busy}
            onRenameColumn={onRenameColumn}
            onReorderColumn={onReorderColumn}
            onDeleteColumn={onDeleteColumn}
            onCreateCard={onCreateCard}
            onUpdateCard={onUpdateCard}
            onMoveCard={onMoveCard}
            onDeleteCard={onDeleteCard}
          />
        ))}

        <aside className="add-column-card" data-spotlight="add-column">
          <form className="stack-form" onSubmit={(e) => void handleAddColumn(e)}>
            <h3>+ 컬럼 추가</h3>
            <input
              type="text"
              value={newColumnTitle}
              onChange={(e) => setNewColumnTitle(e.target.value)}
              placeholder="예: 검토 중"
              aria-label="새 컬럼 이름"
              maxLength={60}
              disabled={busy}
            />
            <button
              type="submit"
              className="btn btn--secondary btn--sm"
              disabled={busy || newColumnTitle.trim() === ''}
            >
              추가
            </button>
          </form>
        </aside>
      </div>
    </main>
  );
}
