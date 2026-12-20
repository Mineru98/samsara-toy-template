import { useState, type FormEvent } from 'react';

interface EmptyWorkspaceProps {
  readonly busy: boolean;
  readonly onCreateStarterBoard: () => Promise<void>;
  readonly onCreateBoard: (input: {
    title: string;
    description: string;
    withDefaultColumns: boolean;
  }) => Promise<boolean>;
}

export function EmptyWorkspace({
  busy,
  onCreateStarterBoard,
  onCreateBoard,
}: EmptyWorkspaceProps) {
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [withDefaultColumns, setWithDefaultColumns] = useState(true);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!title.trim()) {
      return;
    }
    const ok = await onCreateBoard({
      title: title.trim(),
      description: description.trim(),
      withDefaultColumns,
    });
    if (ok) {
      setTitle('');
      setDescription('');
    }
  }

  return (
    <section className="empty-workspace" aria-label="보드 생성">
      <div className="empty-workspace__card">
        <h2>새 보드 시작하기</h2>

        <div className="empty-workspace__actions">
          <button
            type="button"
            className="btn btn--primary"
            disabled={busy}
            onClick={() => void onCreateStarterBoard()}
          >
            {busy ? '생성 중...' : '기본 보드로 시작하기'}
          </button>
        </div>

        <hr className="divider" />

        <form className="stack-form" onSubmit={(e) => void handleSubmit(e)}>
          <h3>직접 만들기</h3>
          <label className="field">
            <span>보드 이름</span>
            <input
              type="text"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="예: 2분기 제품 로드맵"
              maxLength={80}
              required
              disabled={busy}
            />
          </label>
          <label className="field">
            <span>설명 (선택)</span>
            <textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="보드에 대한 간단한 메모"
              maxLength={500}
              rows={2}
              disabled={busy}
            />
          </label>
          <label className="checkbox-field">
            <input
              type="checkbox"
              checked={withDefaultColumns}
              onChange={(e) => setWithDefaultColumns(e.target.checked)}
              disabled={busy}
            />
            <span>기본 컬럼 포함 (할 일 · 진행 중 · 완료)</span>
          </label>
          <button
            type="submit"
            className="btn btn--secondary"
            disabled={busy || title.trim() === ''}
          >
            보드 만들기
          </button>
        </form>
      </div>
    </section>
  );
}
