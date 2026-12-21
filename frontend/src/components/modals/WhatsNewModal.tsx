import { useEffect, useState } from 'react'
import { api, openExternal } from '../../bridge/api'
import { Modal } from './Modal'
import { CHANGELOG_URL, ReleaseNotes } from './ReleaseNotes'

const KEY = 'volley.whatsnew.seen'

/** Opens once for each new version, using the changelog bundled in the app. */
export function WhatsNewModal() {
  const [release, setRelease] = useState<{ version: string; notes: string } | null>(null)

  useEffect(() => {
    void (async () => {
      try {
        const { version } = await api.appInfo()
        if (localStorage.getItem(KEY) === version) return
        const notes = await api.releaseNotes()
        if (notes) setRelease({ version, notes })
      } catch {
        // Release notes are optional; never block the app over them.
      }
    })()
  }, [])

  if (!release) return null

  const close = () => {
    try {
      localStorage.setItem(KEY, release.version)
    } catch {
      // It will simply be shown again next time.
    }
    setRelease(null)
  }

  return (
    <Modal
      title={`What’s new in Volley ${release.version}`}
      onClose={close}
      width={620}
      footer={
        <>
          <button type="button" className="btn" onClick={() => openExternal(CHANGELOG_URL)}>Full changelog on GitHub</button>
          <button type="button" className="btn btn-primary" onClick={close}>Got it</button>
        </>
      }
    >
      <ReleaseNotes notes={release.notes} />
    </Modal>
  )
}
