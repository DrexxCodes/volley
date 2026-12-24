import { transform } from 'sucrase'
import type { Request } from '../types/models'

// The script engine runs JavaScript, so types are stripped first. They are not
// type checked.
function strip(code: string | undefined, where: string): string {
  if (!code?.trim()) return ''
  try {
    return transform(code, { transforms: ['typescript'], disableESTransforms: true }).code
  } catch (e) {
    throw new Error(`${where}: ${e instanceof Error ? e.message : String(e)}`)
  }
}

export function compileSteps(steps: Request[]): Request[] {
  return steps.map((s, i) => ({
    ...s,
    preScript: strip(s.preScript, `Step ${i + 1}, before script`),
    postScript: strip(s.postScript, `Step ${i + 1}, after script`),
  }))
}
