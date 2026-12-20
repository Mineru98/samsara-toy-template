export interface ToastItem {
  readonly id: string;
  readonly tone: 'error' | 'success';
  readonly title: string;
  readonly detail: string;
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
    <aside className="toast-stack" aria-label="알림">
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className={`toast toast--${toast.tone}`}
          role={toast.tone === 'error' ? 'alert' : 'status'}
        >
          <div className="toast__header">
            <div className="toast__title-row">
              <strong>{toast.title}</strong>
            </div>
            <button
              type="button"
              className="btn-icon"
              onClick={() => onDismiss(toast.id)}
              aria-label="알림 닫기"
            >
              ×
            </button>
          </div>
          <p className="toast__detail">{toast.detail}</p>
        </div>
      ))}
    </aside>
  );
}
