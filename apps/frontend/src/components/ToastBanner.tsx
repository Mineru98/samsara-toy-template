import type { ProblemFieldError } from '../api/types';

export interface ToastItem {
  readonly id: string;
  readonly tone: 'error' | 'success';
  readonly title: string;
  readonly detail: string;
  readonly code?: string;
  readonly fieldErrors?: readonly ProblemFieldError[];
}

interface ToastBannerProps {
  readonly toasts: readonly ToastItem[];
  readonly onDismiss: (id: string) => void;
}

export function ToastBanner({ toasts, onDismiss }: ToastBannerProps) {
  if (toasts.length === 0) {
    return null;
  }

  return (
    <aside className="toast-stack" aria-label="Notifications">
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className={`toast toast--${toast.tone}`}
          role={toast.tone === 'error' ? 'alert' : 'status'}
        >
          <div className="toast__header">
            <div className="toast__title-row">
              <strong>{toast.title}</strong>
              {toast.code ? <span className="toast__code">{toast.code}</span> : null}
            </div>
            <button
              type="button"
              className="btn-icon"
              onClick={() => onDismiss(toast.id)}
              aria-label="Dismiss notification"
            >
              ×
            </button>
          </div>
          <p className="toast__detail">{toast.detail}</p>
          {toast.fieldErrors && toast.fieldErrors.length > 0 ? (
            <ul className="toast__errors">
              {toast.fieldErrors.map((item, idx) => (
                <li key={`${toast.id}-${idx}`}>
                  {item.location ? <code>{item.location}</code> : null}{' '}
                  <span>{item.message}</span>
                </li>
              ))}
            </ul>
          ) : null}
        </div>
      ))}
    </aside>
  );
}
