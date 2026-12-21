import { useEffect, useState } from 'react'
import { api } from '../../bridge/api'
import type { Environment } from '../../types/models'
import { useStore } from '../../store/createStore'
import { errMsg, toast } from '../../store/toasts'
import { confirmDialog, promptDialog } from '../../store/ui'
import { refreshEnvironments, setActiveEnvironment, workspaceStore } from '../../store/workspace'
import { KeyValueTable } from '../common/KeyValueTable'
import { Modal } from './Modal'

const GLOBALS = '__globals__'

export function EnvironmentsModal({ onClose }: { onClose: () => void }) {
  const envs = useStore(workspaceStore, (s) => s.environments)
  const globals = useStore(workspaceStore, (s) => s.globals)
  const activeId = useStore(workspaceStore, (s) => s.settings.activeEnvironment)
  const [selected, setSelected] = useState(GLOBALS)
  const [draft, setDraft] = useState<Environment | null>(null)
  const [dirty, setDirty] = useState(false)

  // Load the selected environment into the editor draft.
  useEffect(() => {
    if (selected === GLOBALS) setDraft(globals ?? { id: '', name: 'Globals', variables: [] })
    else setDraft(envs.find((e) => e.id === selected) ?? null)
    setDirty(false)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selected, envs.length, globals === null])

  const save = async () => {
    if (!draft) return
    try {
      if (selected === GLOBALS) await api.saveGlobals(draft)
      else {
        const saved = await api.saveEnvironment(draft)
        if (saved?.id && saved.id !== selected) setSelected(saved.id)
      }
      await refreshEnvironments()
      setDirty(false)
      toast.success('Saved')
    } catch (e) {
      toast.error(errMsg(e))
    }
  }

  const create = (name: string, vars: Environment['variables'] = []) => {
    void (async () => {
      try {
        const saved = await api.saveEnvironment({ id: '', name, variables: vars })
        await refreshEnvironments()
        setSelected(saved.id)
      } catch (e) {
        toast.error(errMsg(e))
      }
    })()
  }

  const current = selected === GLOBALS ? null : envs.find((e) => e.id === selected)

  return (
    <Modal title="Environments" onClose={onClose} width={820} className="modal-tall">
      <div className="env-layout">
        <div className="env-list">
          <button type="button" className={'env-item' + (selected === GLOBALS ? ' active' : '')} onClick={() => setSelected(GLOBALS)}>
            Globals
          </button>
          {envs.map((e) => (
            <button key={e.id} type="button" className={'env-item' + (selected === e.id ? ' active' : '')} onClick={() => setSelected(e.id)}>
              {e.name}
              {activeId === e.id && <span className="pill pill-ok">active</span>}
            </button>
          ))}
          <button
            type="button"
            className="btn btn-sm"
            onClick={() => promptDialog({ title: 'New environment', label: 'Name', confirmLabel: 'Create', onSubmit: (n) => create(n) })}
          >
            Add environment
          </button>
        </div>
        <div className="env-editor">
          {draft ? (
            <>
              <div className="row gap">
                <strong className="grow">{selected === GLOBALS ? 'Globals' : draft.name}</strong>
                {current && (
                  <>
                    <button
                      type="button"
                      className="btn btn-sm"
                      onClick={() => promptDialog({ title: 'Rename environment', label: 'Name', initial: current.name, confirmLabel: 'Rename', onSubmit: (n) => { setDraft({ ...draft, name: n }); setDirty(true) } })}
                    >
                      Rename
                    </button>
                    <button type="button" className="btn btn-sm" onClick={() => create(current.name + ' copy', draft.variables)}>
                      Duplicate
                    </button>
                    <button
                      type="button"
                      className="btn btn-sm btn-danger-outline"
                      onClick={() =>
                        confirmDialog({
                          title: 'Delete environment',
                          message: 'Delete "' + current.name + '"?',
                          confirmLabel: 'Delete',
                          danger: true,
                          onConfirm: async () => {
                            try {
                              await api.deleteEnvironment(current.id)
                              await refreshEnvironments()
                              setSelected(GLOBALS)
                            } catch (e) {
                              toast.error(errMsg(e))
                            }
                          },
                        })
                      }
                    >
                      Delete
                    </button>
                    <button type="button" className="btn btn-sm" disabled={activeId === current.id} onClick={() => void setActiveEnvironment(current.id)}>
                      {activeId === current.id ? 'Active' : 'Set active'}
                    </button>
                  </>
                )}
              </div>
              <KeyValueTable
                rows={draft.variables ?? []}
                onChange={(rows) => {
                  setDraft({ ...draft, variables: rows })
                  setDirty(true)
                }}
                keyPlaceholder="Variable"
                showSecret
                allowBulk={false}
                ariaPrefix="variable"
              />
              <div className="row gap">
                <button type="button" className="btn btn-primary" disabled={!dirty} onClick={() => void save()}>
                  Save changes
                </button>
                {selected === GLOBALS && <span className="muted small">Globals apply when no environment defines the same name.</span>}
              </div>
            </>
          ) : (
            <p className="empty-note">Select an environment.</p>
          )}
        </div>
      </div>
    </Modal>
  )
}
