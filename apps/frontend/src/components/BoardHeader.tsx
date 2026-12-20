import { useState, type FormEvent } from 'react';
import type { BoardDetail, BoardSummary } from '../api/types';

interface BoardHeaderProps {
  readonly apiBaseUrl: string;
  readonly boards: readonly BoardSummary[];
  readonly activeBoard: BoardDetail | null;
  readonly busy: boolean;
  readonly onSelectBoard: (boardId: string) => Promise<void>;
  readonly onCreateBoard: (input: {
    title: string;
    description: string;
    withDefaultColumns: boolean;
  }) => Promise<boolean>;
  readonly onUpdateBoard: (
    boardId: string,
    input: { title: string; description: string },
  ) => Promise<boolean>;
  readonly onDeleteBoard: (boardId: string) => Promise<boolean>;
}

export function BoardHeader({
  apiBaseUrl,
  boards,
  activeBoard,
  busy,
  onSelectBoard,
  onCreateBoard,
  onUpdateBoard,
  onDeleteBoard,
}: BoardHeaderProps) {
  const [showNewForm, setShowNewForm] = useState(false);
  const [newTitle, setNewTitle] = useState('');
  const [newDescription, setNewDescription] = useState('');
  const [withDefaults, setWithDefaults] = useState(true);

  const [editingBoard, setEditingBoard] = useState(false);
  const [editTitle, setEditTitle] = useState('');
  const [editDescription, setEditDescription] = useState('');

  async function handleCreate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!newTitle.trim()) {
      return;
    }
    const ok = await onCreateBoard({
      title: newTitle.trim(),
      description: newDescription.trim(),
      withDefaultColumns: withDefaults,
    });
    if (ok) {
      setNewTitle('');
      setNewDescription('');
      setShowNewForm(false);
    }
  }

  function startEditBoard() {
    if (!activeBoard) {
      return;
    }
    setEditTitle(activeBoard.title);
    setEditDescription(activeBoard.description);
    setEditingBoard(true);
  }

  async function handleEditBoard(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!activeBoard || !editTitle.trim()) {
      return;
    }
    const ok = await onUpdateBoard(activeBoard.id, {
      title: editTitle.trim(),
      description: editDescription.trim(),
    });
    if (ok) {
      setEditingBoard(false);
    }
  }

  return (
    <header className="topbar">
      <div className="topbar__row">
        <div className="brand">
          <span className="brand__mark" aria-hidden="true">
            K
          </span>
          <div>
            <h1 className="brand__title">Kanban Workspace</h1>
            <span className="brand__subtitle">Gin · Huma v2 · SQLite · React</span>
          </div>
        </div>

        <nav className="board-tabs" aria-label="Boards">
          {boards.map((board) => {
            const isActive = activeBoard?.id === board.id;
            return (
              <button
                key={board.id}
                type="button"
                className={`board-tab ${isActive ? 'board-tab--active' : ''}`}
                onClick={() => void onSelectBoard(board.id)}
                disabled={busy}
              >
                <span>{board.title}</span>
                <span className="pill">{board.cardCount}</span>
              </button>
            );
          })}
        </nav>

        <div className="topbar__actions">
          <button
            type="button"
            className="btn btn--primary btn--sm"
            onClick={() => setShowNewForm((open) => !open)}
            disabled={busy}
          >
            {showNewForm ? 'Close' : '+ New Board'}
          </button>
          {activeBoard ? (
            <>
              <button
                type="button"
                className="btn btn--ghost btn--sm"
                onClick={startEditBoard}
                disabled={busy}
              >
                Edit Board
              </button>
              <button
                type="button"
                className="btn btn--danger-ghost btn--sm"
                onClick={() => void onDeleteBoard(activeBoard.id)}
                disabled={busy}
              >
                Delete Board
              </button>
            </>
          ) : null}
          <a
            className="btn btn--ghost btn--sm"
            href={`${apiBaseUrl}/docs`}
            target="_blank"
            rel="noreferrer"
          >
            Swagger /docs ↗
          </a>
        </div>
      </div>

      {showNewForm ? (
        <form className="topbar__panel" onSubmit={(e) => void handleCreate(e)}>
          <input
            type="text"
            value={newTitle}
            onChange={(e) => setNewTitle(e.target.value)}
            placeholder="New board title"
            maxLength={80}
            required
            autoFocus
            disabled={busy}
          />
          <input
            type="text"
            value={newDescription}
            onChange={(e) => setNewDescription(e.target.value)}
            placeholder="Optional description"
            maxLength={500}
            disabled={busy}
          />
          <label className="checkbox-field checkbox-field--inline">
            <input
              type="checkbox"
              checked={withDefaults}
              onChange={(e) => setWithDefaults(e.target.checked)}
              disabled={busy}
            />
            <span>To Do / In Progress / Done</span>
          </label>
          <button type="submit" className="btn btn--primary btn--sm" disabled={busy || !newTitle.trim()}>
            Create
          </button>
        </form>
      ) : null}

      {editingBoard && activeBoard ? (
        <form className="topbar__panel" onSubmit={(e) => void handleEditBoard(e)}>
          <input
            type="text"
            value={editTitle}
            onChange={(e) => setEditTitle(e.target.value)}
            placeholder="Board title"
            maxLength={80}
            required
            autoFocus
            disabled={busy}
          />
          <input
            type="text"
            value={editDescription}
            onChange={(e) => setEditDescription(e.target.value)}
            placeholder="Board description"
            maxLength={500}
            disabled={busy}
          />
          <button type="submit" className="btn btn--primary btn--sm" disabled={busy || !editTitle.trim()}>
            Save
          </button>
          <button
            type="button"
            className="btn btn--ghost btn--sm"
            onClick={() => setEditingBoard(false)}
          >
            Cancel
          </button>
        </form>
      ) : null}
    </header>
  );
}
