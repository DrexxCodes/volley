import type { Request } from '../../types/models'

// Every request sub tab edits the request through this function.
export type UpdateRequest = (fn: (r: Request) => Request) => void
