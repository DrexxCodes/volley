import { useStore } from '../../store/createStore'
import { dismissToast, toastStore } from '../../store/toasts'
import { Icon } from './Icon'

export function Toasts() {
  const toasts = useStore(toastStore, (s) => s.toasts)
  return (
    <div className="toasts" aria-live="polite">
      {toasts.map((t) => (
        <div key={t.id} className={'toast toast-' + t.kind} role="status">
          <Icon name={t.kind === 'error' ? 'warning' : t.kind === 'success' ? 'check' : 'info'} size={15} />
          <span className="toast-msg">{t.message}</span>
          <button type="button" className="icon-btn" aria-label="Dismiss" onClick={() => dismissToast(t.id)}>
            <Icon name="x" size={13} />
          </button>
        </div>
      ))}
    </div>
  )
}
