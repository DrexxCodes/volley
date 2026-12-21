import { copyText } from '../../utils/download'
import { toast } from '../../store/toasts'
import { Modal } from './Modal'

export function SchemaModal({ text, onClose }: { text: string; onClose: () => void }) {
  return (
    <Modal
      title="GraphQL schema (introspection result)"
      onClose={onClose}
      width={760}
      footer={
        <>
          <button
            type="button"
            className="btn"
            onClick={async () => {
              const ok = await copyText(text)
              if (ok) toast.success('Copied')
              else toast.error('Copy failed')
            }}
          >
            Copy
          </button>
          <button type="button" className="btn btn-primary" onClick={onClose}>
            Close
          </button>
        </>
      }
    >
      <pre className="code-view">{text}</pre>
    </Modal>
  )
}
