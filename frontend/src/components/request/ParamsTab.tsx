import type { Request } from '../../types/models'
import { KeyValueTable } from '../common/KeyValueTable'
import { withParams } from '../../utils/requestOps'
import type { UpdateRequest } from './types'

export function ParamsTab({ req, update }: { req: Request; update: UpdateRequest }) {
  return (
    <div className="pane-pad">
      <KeyValueTable
        rows={req.params ?? []}
        onChange={(rows) => update((r) => withParams(r, rows))}
        keyPlaceholder="Parameter"
        showDescription
        ariaPrefix="param"
      />
      <p className="hint">
        Enabled params are written into the URL. Disabled params stay here and are not sent.
      </p>
    </div>
  )
}
