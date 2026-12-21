import { useMemo } from 'react'
import { api } from '../../bridge/api'
import { useStore } from '../../store/createStore'
import { openFromHistory } from '../../store/tabs'
import { errMsg, toast } from '../../store/toasts'
import { confirmDialog } from '../../store/ui'
import { refreshHistory, workspaceStore } from '../../store/workspace'
import type { HistoryEntry } from '../../types/models'
import { formatClock, formatDay, formatMs } from '../../utils/format'
import { MethodBadge, statusClass } from '../common/Badge'
import { Icon } from '../common/Icon'

export function HistoryList() {
  const history = useStore(workspaceStore, (s) => s.history)

  const groups = useMemo(() => {
    const sorted = [...history].sort((a, b) => b.timestamp - a.timestamp)
    const out: Array<{ day: string; items: HistoryEntry[] }> = []
    for (const h of sorted) {
      const day = formatDay(h.timestamp)
      const last = out[out.length - 1]
      if (last && last.day === day) last.items.push(h)
      else out.push({ day, items: [h] })
    }
    return out
  }, [history])

  const remove = async (id: string) => {
    try {
      await api.deleteHistoryEntry(id)
      await refreshHistory()
    } catch (e) {
      toast.error(errMsg(e))
    }
  }

  const clear = () =>
    confirmDialog({
      title: 'Clear history',
      message: 'Remove all ' + history.length + ' history entries?',
      confirmLabel: 'Clear all',
      danger: true,
      onConfirm: async () => {
        try {
          await api.clearHistory()
          await refreshHistory()
        } catch (e) {
          toast.error(errMsg(e))
        }
      },
    })

  return (
    <div className="tree-wrap">
      <div className="side-tools">
        <span className="muted small">{history.length} entries</span>
        <button type="button" className="btn btn-sm" disabled={history.length === 0} onClick={clear}>
          Clear all
        </button>
      </div>
      <div className="tree">
        {groups.length === 0 && <p className="empty-note pad">Requests you send will show up here.</p>}
        {groups.map((g) => (
          <div key={g.day}>
            <div className="history-day">{g.day}</div>
            {g.items.map((h) => (
              <div key={h.id} className="history-row" role="button" tabIndex={0} onClick={() => openFromHistory(h.request)} onKeyDown={(e) => e.key === 'Enter' && openFromHistory(h.request)}>
                <MethodBadge method={h.request.method} kind={h.request.kind} />
                <div className="history-main">
                  <div className="history-url" title={h.request.url}>{h.request.url || '(empty url)'}</div>
                  <div className="history-meta">
                    <span className={'status-text ' + statusClass(h.status, Boolean(h.error))}>{h.status === 0 ? 'Error' : h.status}</span>
                    <span>{formatMs(h.timeMs)}</span>
                    <span>{formatClock(h.timestamp, false)}</span>
                  </div>
                </div>
                <button
                  type="button"
                  className="icon-btn history-del"
                  aria-label="Delete history entry"
                  onClick={(e) => {
                    e.stopPropagation()
                    void remove(h.id)
                  }}
                >
                  <Icon name="trash" size={13} />
                </button>
              </div>
            ))}
          </div>
        ))}
      </div>
    </div>
  )
}
