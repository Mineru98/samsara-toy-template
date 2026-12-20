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
          <span className="stat-chip">{board.columns.length} columns</span>
          <span className="stat-chip">{totalCards} cards</span>
          <button
            type="button"
            className="btn btn--ghost btn--sm"
            onClick={() => void onRefresh()}
            disabled={busy}
          >
            Refresh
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

        <aside className="add-column-card">
          <form className="stack-form" onSubmit={(e) => void handleAddColumn(e)}>
            <h3>+ Add column</h3>
            <input
              type="text"
              value={newColumnTitle}
              onChange={(e) => setNewColumnTitle(e.target.value)}
              placeholder="e.g. In Review"
              maxLength={60}
              disabled={busy}
            />
            <button
              type="submit"
              className="btn btn--secondary btn--sm"
              disabled={busy || newColumnTitle.trim() === ''}
            >
              Add Column
            </button>
          </form>
        </aside>
      </div>
    </main>
  );
}
