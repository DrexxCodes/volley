import { useState } from 'react'
import { useStore } from '../../store/createStore'
import { closeTab, getTab, saveTabAs } from '../../store/tabs'
import { workspaceStore } from '../../store/workspace'
import { listContainers } from '../../utils/tree'
import { Select } from '../common/Select'
import { Modal } from './Modal'

export function SaveRequestModal({ tabId, closeAfter, onClose }: { tabId: string; closeAfter?: boolean; onClose: () => void }) {
  const tree = useStore(workspaceStore, (s) => s.tree)
  const tab = getTab(tabId)
  const options = listContainers(tree)
  const [parent, setParent] = useState(options[0]?.path ?? '')
  const [name, setName] = useState(tab?.request.name || 'New Request')

  const save = async () => {
    if (parent === '' || name.trim() === '') return
    const ok = await saveTabAs(tabId, parent, name.trim())
    if (ok) {
      onClose()
      if (closeAfter) closeTab(tabId, true)
    }
  }

  return (
    <Modal
      title="Save request"
      onClose={onClose}
      width={460}
      footer={
        <>
          <button type="button" className="btn" onClick={onClose}>Cancel</button>
          <button type="button" className="btn btn-primary" disabled={parent === '' || name.trim() === ''} onClick={() => void save()}>
            Save
          </button>
        </>
      }
    >
      <div className="stack">
        <label className="field">
          <span className="field-label">Request name</span>
          <input className="input" autoFocus value={name} onChange={(e) => setName(e.target.value)} onKeyDown={(e) => e.key === 'Enter' && void save()} />
        </label>
        <label className="field">
          <span className="field-label">Save in</span>
          {options.length === 0 ? (
            <p className="empty-note">Create a collection first using "New collection" in the sidebar.</p>
          ) : (
            <Select value={parent} ariaLabel="Save location" options={options.map((o) => ({ value: o.path, label: o.label }))} onChange={setParent} />
          )}
        </label>
      </div>
    </Modal>
  )
}
