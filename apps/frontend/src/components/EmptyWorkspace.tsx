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
    <section className="empty-workspace" aria-label="Empty workspace">
      <div className="empty-workspace__card">
        <span className="eyebrow">Local Workspace</span>
        <h2>No boards in this workspace yet</h2>
        <p className="muted">
          Create a starter board with <strong>To Do</strong>, <strong>In Progress</strong>, and{' '}
          <strong>Done</strong> columns, or start with a custom board below.
        </p>

        <div className="empty-workspace__actions">
          <button
            type="button"
            className="btn btn--primary"
            disabled={busy}
            onClick={() => void onCreateStarterBoard()}
          >
            {busy ? 'Creating...' : 'Create Starter Board (3 Columns + Demo Cards)'}
          </button>
        </div>

        <hr className="divider" />

        <form className="stack-form" onSubmit={(e) => void handleSubmit(e)}>
          <h3>Create a custom board</h3>
          <label className="field">
            <span>Board title</span>
            <input
              type="text"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="e.g. Q1 Product Roadmap"
              maxLength={80}
              required
              disabled={busy}
            />
          </label>
          <label className="field">
            <span>Description (optional)</span>
            <textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Short summary of goals for this board"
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
            <span>Create default columns (To Do, In Progress, Done)</span>
          </label>
          <button
            type="submit"
            className="btn btn--secondary"
            disabled={busy || title.trim() === ''}
          >
            Create Board
          </button>
        </form>
      </div>
    </section>
  );
}
