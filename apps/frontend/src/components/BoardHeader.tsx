import { useEffect, useState, type FormEvent } from 'react';
import type { BoardDetail, BoardSummary } from '../api/types';

interface BoardHeaderProps {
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
  readonly onOpenSpotlight?: () => void;
}

export function BoardHeader({
  boards,
  activeBoard,
  busy,
  onSelectBoard,
  onCreateBoard,
  onUpdateBoard,
  onDeleteBoard,
  onOpenSpotlight,
}: BoardHeaderProps) {
  const [showNewForm, setShowNewForm] = useState(false);
  const [newTitle, setNewTitle] = useState('');
  const [newDescription, setNewDescription] = useState('');
  const [withDefaults, setWithDefaults] = useState(true);

  const [editingBoard, setEditingBoard] = useState(false);
  const [editTitle, setEditTitle] = useState('');
  const [editDescription, setEditDescription] = useState('');

  useEffect(() => {
    setEditingBoard(false);
  }, [activeBoard?.id]);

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

  function toggleNewForm() {
    setEditingBoard(false);
    setShowNewForm((open) => !open);
  }

  function startEditBoard() {
    if (!activeBoard) {
      return;
    }
    setShowNewForm(false);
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

  function handleReplaySpotlight() {
    setShowNewForm(false);
    setEditingBoard(false);
    onOpenSpotlight?.();
  }

  return (
    <header className="topbar">
      <div className="topbar__row">
        <div className="brand">
          <span className="brand__mark" aria-hidden="true">
            <svg width="18" height="18" viewBox="0 0 18 18" fill="none">
              <rect x="2" y="2.5" width="3.8" height="13" rx="1.2" fill="currentColor" />
              <rect x="7.1" y="2.5" width="3.8" height="9.2" rx="1.2" fill="currentColor" opacity="0.88" />
              <rect x="12.2" y="2.5" width="3.8" height="6.4" rx="1.2" fill="currentColor" opacity="0.72" />
            </svg>
          </span>
          <h1 className="brand__title">워크보드</h1>
        </div>

        <nav className="board-tabs" aria-label="보드 목록">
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
          <div className="topbar__board-actions" data-spotlight="board-actions">
            <button
              type="button"
              className="btn btn--primary btn--sm"
              onClick={toggleNewForm}
              disabled={busy}
            >
              {showNewForm ? '닫기' : '+ 새 보드'}
            </button>
            {activeBoard ? (
              <>
                <button
                  type="button"
                  className="btn btn--ghost btn--sm"
                  onClick={startEditBoard}
                  disabled={busy}
                >
                  편집
                </button>
                <button
                  type="button"
                  className="btn btn--danger-ghost btn--sm"
                  onClick={() => void onDeleteBoard(activeBoard.id)}
                  disabled={busy}
                >
                  삭제
                </button>
              </>
            ) : null}
          </div>

          {activeBoard && onOpenSpotlight ? (
            <button
              type="button"
              className="btn-help"
              onClick={handleReplaySpotlight}
              title="사용 안내 보기"
              aria-label="사용 안내 보기"
              disabled={busy}
            >
              ?
            </button>
          ) : null}
        </div>
      </div>

      {showNewForm ? (
        <form className="topbar__panel" onSubmit={(e) => void handleCreate(e)}>
          <input
            type="text"
            value={newTitle}
            onChange={(e) => setNewTitle(e.target.value)}
            placeholder="새 보드 이름"
            aria-label="새 보드 이름"
            maxLength={80}
            required
            autoFocus
            disabled={busy}
          />
          <input
            type="text"
            value={newDescription}
            onChange={(e) => setNewDescription(e.target.value)}
            placeholder="설명 (선택)"
            aria-label="보드 설명"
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
            <span>기본 컬럼 (할 일 · 진행 중 · 완료)</span>
          </label>
          <button
            type="submit"
            className="btn btn--primary btn--sm"
            disabled={busy || !newTitle.trim()}
          >
            만들기
          </button>
        </form>
      ) : null}

      {editingBoard && activeBoard ? (
        <form className="topbar__panel" onSubmit={(e) => void handleEditBoard(e)}>
          <input
            type="text"
            value={editTitle}
            onChange={(e) => setEditTitle(e.target.value)}
            placeholder="보드 이름"
            aria-label="보드 이름"
            maxLength={80}
            required
            autoFocus
            disabled={busy}
          />
          <input
            type="text"
            value={editDescription}
            onChange={(e) => setEditDescription(e.target.value)}
            placeholder="설명 (선택)"
            aria-label="보드 설명"
            maxLength={500}
            disabled={busy}
          />
          <button
            type="submit"
            className="btn btn--primary btn--sm"
            disabled={busy || !editTitle.trim()}
          >
            저장
          </button>
          <button
            type="button"
            className="btn btn--ghost btn--sm"
            onClick={() => setEditingBoard(false)}
          >
            취소
          </button>
        </form>
      ) : null}
    </header>
  );
}
