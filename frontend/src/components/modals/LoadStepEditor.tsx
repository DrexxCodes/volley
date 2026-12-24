import { useState } from 'react'
import type { Request } from '../../types/models'
import { withUrl } from '../../utils/requestOps'
import { CodeArea } from '../common/CodeArea'
import { Select } from '../common/Select'
import { Tabs } from '../common/Tabs'
import { AuthTab } from '../request/AuthTab'
import { BodyTab } from '../request/BodyTab'
import { CapturesTab } from '../request/CapturesTab'
import { HeadersTab } from '../request/HeadersTab'
import { ParamsTab } from '../request/ParamsTab'
import type { UpdateRequest } from '../request/types'

const METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS'].map((m) => ({ value: m, label: m }))

const BEFORE = `// Runs before every send. TypeScript is fine.
const ref: string = "ref-" + volley.env.get("iteration") + "-" + Date.now()
volley.env.set("reference", ref)   // then use {{reference}} anywhere`

const AFTER = `// Runs after the response.
const data = volley.response.json() as { id: string }
volley.env.set("cartId", data.id)  // a later step can use {{cartId}}
volley.test("created", () => volley.expect(volley.response.status).toBe(201))`

export function LoadStepEditor({ req, update }: { req: Request; update: UpdateRequest }) {
  const [tab, setTab] = useState('params')
  const tabs = [
    { id: 'params', label: 'Params' },
    { id: 'headers', label: 'Headers' },
    { id: 'body', label: 'Body' },
    { id: 'auth', label: 'Auth' },
    { id: 'extract', label: 'Extract' },
    { id: 'script', label: req.preScript || req.postScript ? 'Script •' : 'Script' },
  ]
  return (
    <div className="stack load-step">
      <label className="field">
        <span className="field-label">Step name</span>
        <input className="input input-sm" value={req.name} onChange={(e) => update((r) => ({ ...r, name: e.target.value }))} />
      </label>
      <div className="row gap">
        <Select value={req.method} ariaLabel="Method" options={METHODS} onChange={(method) => update((r) => ({ ...r, method }))} />
        <input className="input mono grow" value={req.url} aria-label="URL" placeholder="http://localhost:5000/v1/cart" onChange={(e) => update((r) => withUrl(r, e.target.value))} />
      </div>
      <Tabs tabs={tabs} active={tab} onChange={setTab} />
      {tab === 'params' && <ParamsTab req={req} update={update} />}
      {tab === 'headers' && <HeadersTab req={req} update={update} />}
      {tab === 'body' && <BodyTab req={req} path="" update={update} />}
      {tab === 'auth' && <AuthTab req={req} path="" update={update} />}
      {tab === 'extract' && <CapturesTab req={req} update={update} />}
      {tab === 'script' && (
        <>
          <div className="field">
            <span className="field-label">Before request (TypeScript)</span>
            <CodeArea language="ts" minHeight={140} ariaLabel="Before request script" placeholder={BEFORE} value={req.preScript ?? ''} onChange={(v) => update((r) => ({ ...r, preScript: v }))} />
          </div>
          <div className="field">
            <span className="field-label">After response (TypeScript)</span>
            <CodeArea language="ts" minHeight={140} ariaLabel="After response script" placeholder={AFTER} value={req.postScript ?? ''} onChange={(v) => update((r) => ({ ...r, postScript: v }))} />
          </div>
        </>
      )}
    </div>
  )
}
