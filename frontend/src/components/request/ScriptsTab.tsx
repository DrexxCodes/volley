import type { Request } from '../../types/models'
import { CodeArea } from '../common/CodeArea'
import type { UpdateRequest } from './types'

const CHEAT = `volley.env.get(key) / .set(key, value) / .unset(key)

Pre-request (writable):
  volley.request.url, .method, .headers (object), .body (string)

Post-response (read only):
  volley.response.status, .statusText, .headers (lowercased object)
  volley.response.time (ms), .size, .text(), .json()

Tests:
  volley.test(name, fn)
  volley.expect(value).toBe / toEqual / toContain / toMatch
                      toBeGreaterThan / toBeLessThan
                      toBeTruthy / toBeFalsy / toHaveProperty
  volley.expect(value).not.toBe(...)

Helpers:
  volley.crypto.sha256(s)  .md5(s)  .hmacSha256(key, s)
  volley.crypto.base64Encode(s)  .base64Decode(s)

console.log(...) shows up in the Console tab.`

export function ScriptsTab({ req, update }: { req: Request; update: UpdateRequest }) {
  return (
    <div className="pane-pad stack">
      <details className="cheat">
        <summary>Script API cheat sheet</summary>
        <pre className="code-view small">{CHEAT}</pre>
      </details>
      <span className="field-label">Pre-request script</span>
      <CodeArea
        value={req.preScript ?? ''}
        onChange={(v) => update((r) => ({ ...r, preScript: v }))}
        minHeight={150}
        language="ts"
        ariaLabel="Pre-request script"
        placeholder={"volley.request.headers['X-Time'] = String(Date.now())"}
      />
      <span className="field-label">Post-response script</span>
      <CodeArea
        value={req.postScript ?? ''}
        onChange={(v) => update((r) => ({ ...r, postScript: v }))}
        minHeight={150}
        language="ts"
        ariaLabel="Post-response script"
        placeholder={"volley.test('status is 200', () => volley.expect(volley.response.status).toBe(200))"}
      />
    </div>
  )
}
