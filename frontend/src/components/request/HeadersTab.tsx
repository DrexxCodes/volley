import type { Request } from '../../types/models'
import { KeyValueTable } from '../common/KeyValueTable'
import type { UpdateRequest } from './types'

export function HeadersTab({ req, update }: { req: Request; update: UpdateRequest }) {
  return (
    <div className="pane-pad">
      <KeyValueTable
        rows={req.headers ?? []}
        onChange={(rows) => update((r) => ({ ...r, headers: rows }))}
        keyPlaceholder="Header"
        showDescription
        headerNames
        ariaPrefix="header"
      />
      {req.kind === 'http' && (
        <p className="hint">
          Volley adds these automatically unless you set them here: User-Agent, Accept, Host, Content-Length,
          Content-Type (from the body mode) and Authorization (from the Auth tab).
        </p>
      )}
    </div>
  )
}
