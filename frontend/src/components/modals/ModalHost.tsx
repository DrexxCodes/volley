import { useEffect } from 'react'
import { useStore } from '../../store/createStore'
import { closeModalAt, closeTopModal, uiStore } from '../../store/ui'
import type { ModalState } from '../../store/ui'
import { ConfirmDialog } from './ConfirmDialog'
import { EnvironmentsModal } from './EnvironmentsModal'
import { FolderSettingsModal } from './FolderSettingsModal'
import { ImportModal } from './ImportModal'
import { LoadTestModal } from './LoadTestModal'
import { MirrorModal } from './MirrorModal'
import { MockModal } from './MockModal'
import { PromptDialog } from './PromptDialog'
import { RunnerModal } from './RunnerModal'
import { RemoteModal } from '../remote/RemoteModal'
import { SaveRequestModal } from './SaveRequestModal'
import { SchemaModal } from './SchemaModal'
import { SettingsModal } from './SettingsModal'
import { SnippetModal } from './SnippetModal'

function renderModal(m: ModalState, close: () => void) {
  switch (m.type) {
    case 'settings':
      return <SettingsModal onClose={close} />
    case 'environments':
      return <EnvironmentsModal onClose={close} />
    case 'import':
      return <ImportModal onClose={close} />
    case 'snippet':
      return <SnippetModal tabId={m.tabId} onClose={close} />
    case 'runner':
      return <RunnerModal path={m.path} onClose={close} />
    case 'loadtest':
      return <LoadTestModal path={m.path} tabId={m.tabId} onClose={close} />
    case 'mock':
      return <MockModal onClose={close} />
    case 'mirror':
      return <MirrorModal onClose={close} />
    case 'remote':
      return <RemoteModal tab={m.tab} onClose={close} />
    case 'folder':
      return <FolderSettingsModal path={m.path} onClose={close} />
    case 'saveRequest':
      return <SaveRequestModal tabId={m.tabId} closeAfter={m.closeAfter} onClose={close} />
    case 'schema':
      return <SchemaModal text={m.text} onClose={close} />
    case 'confirm':
      return (
        <ConfirmDialog title={m.title} message={m.message} confirmLabel={m.confirmLabel} danger={m.danger} onConfirm={m.onConfirm} onClose={close} />
      )
    case 'prompt':
      return (
        <PromptDialog title={m.title} label={m.label} initial={m.initial} confirmLabel={m.confirmLabel} onSubmit={m.onSubmit} onClose={close} />
      )
  }
}

// Renders the stack of open modals. Esc closes the top one and the page
// behind is locked from scrolling while any modal is open.
export function ModalHost() {
  const modals = useStore(uiStore, (s) => s.modals)

  useEffect(() => {
    if (modals.length === 0) return
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const key = (e: KeyboardEvent) => {
      if (e.key === 'Escape') closeTopModal()
    }
    window.addEventListener('keydown', key)
    return () => {
      document.body.style.overflow = prev
      window.removeEventListener('keydown', key)
    }
  }, [modals.length > 0])

  return (
    <>
      {modals.map((m, i) => (
        <div key={i}>{renderModal(m, () => closeModalAt(i))}</div>
      ))}
    </>
  )
}
