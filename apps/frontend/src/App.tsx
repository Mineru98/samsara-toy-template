import { useCallback, useEffect, useState } from 'react';
import { api } from './api/client';
import { ApiError, type BoardDetail, type BoardSummary } from './api/types';
import { BoardHeader } from './components/BoardHeader';
import { BoardView } from './components/BoardView';
import { EmptyWorkspace } from './components/EmptyWorkspace';
import { ToastBanner, type ToastItem } from './components/ToastBanner';

type WorkspaceState =
  | { readonly kind: 'loading' }
  | { readonly kind: 'error'; readonly message: string }
  | { readonly kind: 'empty' }
  | {
      readonly kind: 'ready';
      readonly boards: readonly BoardSummary[];
      readonly activeBoard: BoardDetail;
    };

export function App() {
  const [state, setState] = useState<WorkspaceState>({ kind: 'loading' });
  const [busy, setBusy] = useState(false);
  const [toasts, setToasts] = useState<readonly ToastItem[]>([]);

  const pushToast = useCallback((toast: Omit<ToastItem, 'id'>) => {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
    setToasts((prev) => [...prev.slice(-3), { ...toast, id }]);
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((item) => item.id !== id));
    }, 6000);
  }, []);

  const reportError = useCallback(
    (error: unknown, fallbackTitle: string) => {
      if (error instanceof ApiError) {
        pushToast({
          tone: 'error',
          title: error.title || fallbackTitle,
          detail: error.detail,
          code: error.code,
          fieldErrors: error.errors,
        });
        return;
      }
      pushToast({
        tone: 'error',
        title: fallbackTitle,
        detail: error instanceof Error ? error.message : 'An unexpected error occurred.',
      });
    },
    [pushToast],
  );

  const loadWorkspace = useCallback(async (preferredBoardId?: string) => {
    try {
      const boards = await api.listBoards();
      if (boards.length === 0) {
        setState({ kind: 'empty' });
        return;
      }
      const target =
        boards.find((item) => item.id === preferredBoardId) ?? boards[0];
      if (!target) {
        setState({ kind: 'empty' });
        return;
      }
      const activeBoard = await api.getBoard(target.id);
      setState({ kind: 'ready', boards, activeBoard });
    } catch (error) {
      const message =
        error instanceof ApiError
          ? error.detail
          : error instanceof Error
            ? error.message
            : 'Unable to load workspace.';
      setState({ kind: 'error', message });
      reportError(error, 'Failed to load workspace');
    }
  }, [reportError]);

  useEffect(() => {
    void loadWorkspace();
  }, [loadWorkspace]);

  async function runAction(
    fallbackErrorTitle: string,
    action: () => Promise<string | undefined>,
    successMessage?: string,
  ): Promise<boolean> {
    setBusy(true);
    try {
      const preferredBoardId = await action();
      await loadWorkspace(preferredBoardId);
      if (successMessage) {
        pushToast({
          tone: 'success',
          title: 'Saved',
          detail: successMessage,
        });
      }
      return true;
    } catch (error) {
      reportError(error, fallbackErrorTitle);
      return false;
    } finally {
      setBusy(false);
    }
  }

  const activeBoardId = state.kind === 'ready' ? state.activeBoard.id : undefined;

  async function handleCreateStarterBoard() {
    await runAction(
      'Could not create starter board',
      async () => {
        const created = await api.createBoard({
          title: 'Starter Kanban Board',
          description: '3-column workspace ready for exploring CRUD and card movement.',
          withDefaultColumns: true,
        });
        const [todo, inProgress, done] = created.columns;
        if (todo) {
          await api.createCard(todo.id, {
            title: 'Inspect Swagger UI at /docs',
            description: 'Review OpenAPI 3.1 schemas, examples, and Problem Details responses.',
          });
        }
        if (inProgress) {
          await api.createCard(inProgress.id, {
            title: 'Test moving cards across columns',
            description: 'Click the left/right move buttons to trigger POST /cards/{cardId}/move.',
          });
        }
        if (done) {
          await api.createCard(done.id, {
            title: 'Connect React + Vite to Gin + Huma',
            description: 'Zero authentication required for this local educational template.',
          });
        }
        return created.id;
      },
      'Starter board created with To Do, In Progress, and Done columns.',
    );
  }

  return (
    <div className="app-shell">
      <BoardHeader
        apiBaseUrl={api.baseUrl}
        boards={state.kind === 'ready' ? state.boards : []}
        activeBoard={state.kind === 'ready' ? state.activeBoard : null}
        busy={busy}
        onSelectBoard={async (boardId) => {
          setBusy(true);
          try {
            await loadWorkspace(boardId);
          } finally {
            setBusy(false);
          }
        }}
        onCreateBoard={(input) =>
          runAction(
            'Could not create board',
            async () => {
              const created = await api.createBoard(input);
              return created.id;
            },
            `Created board "${input.title}".`,
          )
        }
        onUpdateBoard={(boardId, input) =>
          runAction(
            'Could not update board',
            async () => {
              await api.updateBoard(boardId, input);
              return boardId;
            },
            'Board updated.',
          )
        }
        onDeleteBoard={(boardId) =>
          runAction(
            'Could not delete board',
            async () => {
              await api.deleteBoard(boardId);
              return undefined;
            },
            'Board deleted.',
          )
        }
      />

      {state.kind === 'loading' ? (
        <section className="status-panel" aria-live="polite">
          <p>Loading boards from {api.baseUrl}...</p>
        </section>
      ) : null}

      {state.kind === 'error' ? (
        <section className="status-panel status-panel--error" role="alert">
          <h2>Backend unavailable</h2>
          <p>{state.message}</p>
          <p className="muted">
            Start the Go server with <code>make backend</code> and retry.
          </p>
          <button
            type="button"
            className="btn btn--primary"
            onClick={() => void loadWorkspace()}
          >
            Retry Connection
          </button>
        </section>
      ) : null}

      {state.kind === 'empty' ? (
        <EmptyWorkspace
          busy={busy}
          onCreateStarterBoard={handleCreateStarterBoard}
          onCreateBoard={(input) =>
            runAction(
              'Could not create board',
              async () => {
                const created = await api.createBoard(input);
                return created.id;
              },
              `Created board "${input.title}".`,
            )
          }
        />
      ) : null}

      {state.kind === 'ready' ? (
        <BoardView
          board={state.activeBoard}
          busy={busy}
          onRefresh={() => loadWorkspace(state.activeBoard.id)}
          onCreateColumn={(boardId, title) =>
            runAction('Could not create column', async () => {
              await api.createColumn(boardId, { title });
              return boardId;
            })
          }
          onRenameColumn={(columnId, title) =>
            runAction('Could not rename column', async () => {
              await api.updateColumn(columnId, { title });
              return activeBoardId;
            })
          }
          onReorderColumn={(columnId, position) =>
            runAction('Could not reorder column', async () => {
              await api.updateColumn(columnId, { position });
              return activeBoardId;
            })
          }
          onDeleteColumn={(columnId) =>
            runAction('Could not delete column', async () => {
              await api.deleteColumn(columnId);
              return activeBoardId;
            })
          }
          onCreateCard={(columnId, input) =>
            runAction('Could not create card', async () => {
              await api.createCard(columnId, input);
              return activeBoardId;
            })
          }
          onUpdateCard={(cardId, input) =>
            runAction('Could not update card', async () => {
              await api.updateCard(cardId, input);
              return activeBoardId;
            })
          }
          onMoveCard={(cardId, targetColumnId, position) =>
            runAction('Could not move card', async () => {
              await api.moveCard(cardId, { targetColumnId, position });
              return activeBoardId;
            })
          }
          onDeleteCard={(cardId) =>
            runAction('Could not delete card', async () => {
              await api.deleteCard(cardId);
              return activeBoardId;
            })
          }
        />
      ) : null}

      <ToastBanner
        toasts={toasts}
        onDismiss={(id) => setToasts((prev) => prev.filter((item) => item.id !== id))}
      />
    </div>
  );
}

export default App;
