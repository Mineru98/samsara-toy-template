import { useCallback, useEffect, useRef, useState } from 'react';
import { api } from './api/client';
import type { BoardDetail, BoardSummary } from './api/types';
import { BoardHeader } from './components/BoardHeader';
import { BoardView } from './components/BoardView';
import { EmptyWorkspace } from './components/EmptyWorkspace';
import { SpotlightTour } from './components/SpotlightTour';
import { ToastBanner, type ToastItem } from './components/ToastBanner';
import {
  BOARD_SPOTLIGHT_STEPS,
  hasSeenSpotlight,
  markSpotlightSeen,
} from './onboarding/spotlight';
import { formatErrorDetail } from './utils/errorMessages';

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
  const [spotlightOpen, setSpotlightOpen] = useState(false);
  const autoSpotlightCheckedRef = useRef(false);

  const pushToast = useCallback((toast: Omit<ToastItem, 'id'>) => {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
    setToasts((prev) => [...prev.slice(-3), { ...toast, id }]);
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((item) => item.id !== id));
    }, 5000);
  }, []);

  const reportError = useCallback(
    (error: unknown, fallbackTitle: string) => {
      pushToast({
        tone: 'error',
        title: fallbackTitle,
        detail: formatErrorDetail(error),
      });
    },
    [pushToast],
  );

  const loadWorkspace = useCallback(
    async (preferredBoardId?: string) => {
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
        const message = formatErrorDetail(error);
        setState({ kind: 'error', message });
        reportError(error, '보드를 불러오지 못했습니다');
      }
    },
    [reportError],
  );

  useEffect(() => {
    void loadWorkspace();
  }, [loadWorkspace]);

  useEffect(() => {
    if (state.kind !== 'ready') {
      setSpotlightOpen(false);
      return;
    }
    if (autoSpotlightCheckedRef.current) {
      return;
    }
    autoSpotlightCheckedRef.current = true;
    if (hasSeenSpotlight()) {
      return;
    }
    const rafId = requestAnimationFrame(() => {
      setSpotlightOpen(true);
    });
    return () => cancelAnimationFrame(rafId);
  }, [state.kind]);

  const handleCloseSpotlight = useCallback(() => {
    markSpotlightSeen();
    setSpotlightOpen(false);
  }, []);

  const handleOpenSpotlight = useCallback(() => {
    setSpotlightOpen(true);
  }, []);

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
          title: '저장됨',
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
      '보드를 만들지 못했습니다',
      async () => {
        const created = await api.createBoard({
          title: '팀 프로젝트 보드',
          description: '주요 업무와 진행 현황',
          withDefaultColumns: true,
        });
        const [todo, inProgress, done] = created.columns;
        if (todo) {
          await api.createCard(todo.id, {
            title: '주간 회의 안건 정리',
            description: '팀원별 주요 공유 사항과 논의할 항목을 정리합니다.',
          });
        }
        if (inProgress) {
          await api.createCard(inProgress.id, {
            title: '신규 페이지 디자인 검토',
            description: '모바일 화면 간격과 주요 버튼 배치를 확인합니다.',
          });
        }
        if (done) {
          await api.createCard(done.id, {
            title: '이번 달 일정표 공유',
            description: '주요 마일스톤과 담당 일정을 팀 채널에 공유했습니다.',
          });
        }
        return created.id;
      },
      '기본 보드가 생성되었습니다.',
    );
  }

  return (
    <div className="app-shell">
      <BoardHeader
        boards={state.kind === 'ready' ? state.boards : []}
        activeBoard={state.kind === 'ready' ? state.activeBoard : null}
        busy={busy}
        onOpenSpotlight={state.kind === 'ready' ? handleOpenSpotlight : undefined}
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
            '보드를 만들지 못했습니다',
            async () => {
              const created = await api.createBoard(input);
              return created.id;
            },
            `"${input.title}" 보드를 만들었습니다.`,
          )
        }
        onUpdateBoard={(boardId, input) =>
          runAction(
            '보드를 수정하지 못했습니다',
            async () => {
              await api.updateBoard(boardId, input);
              return boardId;
            },
            '보드 정보를 수정했습니다.',
          )
        }
        onDeleteBoard={(boardId) =>
          runAction(
            '보드를 삭제하지 못했습니다',
            async () => {
              await api.deleteBoard(boardId);
              return undefined;
            },
            '보드를 삭제했습니다.',
          )
        }
      />

      {state.kind === 'loading' ? (
        <section className="status-panel" aria-live="polite">
          <p>보드를 불러오는 중입니다...</p>
        </section>
      ) : null}

      {state.kind === 'error' ? (
        <section className="status-panel status-panel--error" role="alert">
          <h2>일시적으로 연결할 수 없습니다</h2>
          <p className="muted">{state.message}</p>
          <button
            type="button"
            className="btn btn--primary"
            onClick={() => void loadWorkspace()}
          >
            다시 시도
          </button>
        </section>
      ) : null}

      {state.kind === 'empty' ? (
        <EmptyWorkspace
          busy={busy}
          onCreateStarterBoard={handleCreateStarterBoard}
          onCreateBoard={(input) =>
            runAction(
              '보드를 만들지 못했습니다',
              async () => {
                const created = await api.createBoard(input);
                return created.id;
              },
              `"${input.title}" 보드를 만들었습니다.`,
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
            runAction('컬럼을 추가하지 못했습니다', async () => {
              await api.createColumn(boardId, { title });
              return boardId;
            })
          }
          onRenameColumn={(columnId, title) =>
            runAction('컬럼 이름을 수정하지 못했습니다', async () => {
              await api.updateColumn(columnId, { title });
              return activeBoardId;
            })
          }
          onReorderColumn={(columnId, position) =>
            runAction('컬럼 순서를 변경하지 못했습니다', async () => {
              await api.updateColumn(columnId, { position });
              return activeBoardId;
            })
          }
          onDeleteColumn={(columnId) =>
            runAction('컬럼을 삭제하지 못했습니다', async () => {
              await api.deleteColumn(columnId);
              return activeBoardId;
            })
          }
          onCreateCard={(columnId, input) =>
            runAction('카드를 추가하지 못했습니다', async () => {
              await api.createCard(columnId, input);
              return activeBoardId;
            })
          }
          onUpdateCard={(cardId, input) =>
            runAction('카드를 수정하지 못했습니다', async () => {
              await api.updateCard(cardId, input);
              return activeBoardId;
            })
          }
          onMoveCard={(cardId, targetColumnId, position) =>
            runAction('카드를 이동하지 못했습니다', async () => {
              await api.moveCard(cardId, { targetColumnId, position });
              return activeBoardId;
            })
          }
          onDeleteCard={(cardId) =>
            runAction('카드를 삭제하지 못했습니다', async () => {
              await api.deleteCard(cardId);
              return activeBoardId;
            })
          }
        />
      ) : null}

      <SpotlightTour
        open={spotlightOpen}
        steps={BOARD_SPOTLIGHT_STEPS}
        onClose={handleCloseSpotlight}
      />

      <ToastBanner
        toasts={toasts}
        onDismiss={(id) => setToasts((prev) => prev.filter((item) => item.id !== id))}
      />
    </div>
  );
}

export default App;
