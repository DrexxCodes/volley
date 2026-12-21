import { useEffect, useState } from 'react'
import { api } from '../../bridge/api'
import type { FolderMeta } from '../../types/models'
import { errMsg, toast } from '../../store/toasts'
import { refreshTree } from '../../store/workspace'
import { KeyValueTable } from '../common/KeyValueTable'
import { Tabs } from '../common/Tabs'
import { Spinner } from '../common/Spinner'
import { AuthEditor } from '../request/AuthTab'
import { Modal } from './Modal'

// Edits a folder or collection. Its headers, variables and auth are what
// requests below it inherit.
export function FolderSettingsModal({ path, onClose }: { path: string; onClose: () => void }) {
  const [meta, setMeta] = useState<FolderMeta | null>(null)
  const [tab, setTab] = useState('desc')

  useEffect(() => {
    api
      .getFolderMeta(path)
      .then((m) => setMeta({ ...m, headers: m.headers ?? [], variables: m.variables ?? [], auth: m.auth ?? { type: 'none' } }))
      .catch((e) => {
        toast.error(errMsg(e))
        onClose()
      })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [path])

  const save = async () => {
    if (!meta) return
    try {
      await api.saveFolderMeta(path, meta)
      await refreshTree()
      toast.success('Saved')
      onClose()
    } catch (e) {
      toast.error(errMsg(e))
    }
  }

  return (
    <Modal
      title={'Settings: ' + (meta?.name ?? '')}
      onClose={onClose}
      width={680}
      footer={
        <>
          <button type="button" className="btn" onClick={onClose}>Cancel</button>
          <button type="button" className="btn btn-primary" disabled={!meta} onClick={() => void save()}>Save</button>
        </>
      }
    >
      {!meta ? (
        <Spinner />
      ) : (
        <div className="stack">
          <p className="hint top">Requests inside inherit these headers, variables and auth.</p>
          <Tabs
            active={tab}
            onChange={setTab}
            tabs={[
              { id: 'desc', label: 'Description' },
              { id: 'headers', label: 'Headers' },
              { id: 'vars', label: 'Variables' },
              { id: 'auth', label: 'Auth' },
            ]}
          />
          {tab === 'desc' && (
            <textarea
              className="code-area"
              style={{ minHeight: 160 }}
              aria-label="Description"
              value={meta.description ?? ''}
              onChange={(e) => setMeta({ ...meta, description: e.target.value })}
            />
          )}
          {tab === 'headers' && (
            <KeyValueTable rows={meta.headers} onChange={(rows) => setMeta({ ...meta, headers: rows })} headerNames keyPlaceholder="Header" ariaPrefix="header" />
          )}
          {tab === 'vars' && (
            <KeyValueTable rows={meta.variables} onChange={(rows) => setMeta({ ...meta, variables: rows })} keyPlaceholder="Variable" showSecret ariaPrefix="variable" />
          )}
          {tab === 'auth' && (
            <AuthEditor auth={meta.auth} path={path} allowInherit={false} onChange={(p) => setMeta({ ...meta, auth: { ...meta.auth, ...p } })} />
          )}
        </div>
      )}
    </Modal>
  )
}
