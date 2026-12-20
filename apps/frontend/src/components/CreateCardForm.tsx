import { useState, type FormEvent } from 'react';

interface CreateCardFormProps {
  readonly columnTitle: string;
  readonly busy: boolean;
  readonly onCreate: (input: { title: string; description: string }) => Promise<boolean>;
}

export function CreateCardForm({ columnTitle, busy, onCreate }: CreateCardFormProps) {
  const [open, setOpen] = useState(false);
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!title.trim()) {
      return;
    }
    const ok = await onCreate({
      title: title.trim(),
      description: description.trim(),
    });
    if (ok) {
      setTitle('');
      setDescription('');
      setOpen(false);
    }
  }

  if (!open) {
    return (
      <button
        type="button"
        className="add-card-trigger"
        onClick={() => setOpen(true)}
        disabled={busy}
      >
        + Add card to {columnTitle}
      </button>
    );
  }

  return (
    <form className="card-form" onSubmit={(e) => void handleSubmit(e)}>
      <input
        type="text"
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        placeholder="Card title"
        maxLength={120}
        required
        autoFocus
        disabled={busy}
      />
      <textarea
        value={description}
        onChange={(e) => setDescription(e.target.value)}
        placeholder="Description (optional)"
        maxLength={2000}
        rows={2}
        disabled={busy}
      />
      <div className="card-form__actions">
        <button
          type="submit"
          className="btn btn--primary btn--sm"
          disabled={busy || title.trim() === ''}
        >
          Add Card
        </button>
        <button
          type="button"
          className="btn btn--ghost btn--sm"
          onClick={() => {
            setOpen(false);
            setTitle('');
            setDescription('');
          }}
        >
          Cancel
        </button>
      </div>
    </form>
  );
}
