import type { KeyValue } from '../types/models'

// Headers typed as "Name: value", one per line.
export function parseHeaderLines(text: string): KeyValue[] {
  return text.split('\n').flatMap((line) => {
    const at = line.indexOf(':')
    const key = line.slice(0, at).trim()
    return at > 0 && key ? [{ key, value: line.slice(at + 1).trim(), enabled: true }] : []
  })
}
