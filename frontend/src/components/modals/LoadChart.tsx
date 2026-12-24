import { useState } from 'react'
import type { LoadProgress, LoadResult } from '../../types/models'
import { formatMs } from '../../utils/format'

interface Point {
  second: number
  done: number
  failed: number
  avgMs: number
  share: number // how much of that second the test was running
}

// Progress events carry running totals, so take the difference between them.
function fromProgress(progress: LoadProgress[]): Point[] {
  return progress.map((p, i) => {
    const prev = progress[i - 1]
    const done = p.sent - (prev?.sent ?? 0)
    const time = p.avgMs * p.sent - (prev ? prev.avgMs * prev.sent : 0)
    return { second: i + 1, done, failed: p.errors - (prev?.errors ?? 0), avgMs: done > 0 ? time / done : 0, share: 1 }
  })
}

function fromResult(r: LoadResult): Point[] {
  return (r.series ?? []).map((s) => ({
    second: s.second + 1,
    done: s.count,
    failed: s.errors,
    avgMs: s.avgMs,
    share: Math.min(1, Math.max(0, r.durationSec - s.second)),
  }))
}

function Bars({ title, help, points, value, show, color, onHover }: {
  title: string
  help: string
  points: Point[]
  value: (p: Point) => number
  show: (v: number) => string
  color: string
  onHover: (p: Point | null) => void
}) {
  const top = Math.max(...points.map(value), 0)
  return (
    <div>
      <strong className="small">{title}</strong>
      <p className="muted small load-help">{help}</p>
      <div className="load-plot">
        <div className="load-axis muted small"><span>{show(top)}</span><span>{show(top / 2)}</span><span>0</span></div>
        <div className="load-bars" onMouseLeave={() => onHover(null)}>
          {points.map((p) => (
            <div key={p.second} className="load-col" onMouseEnter={() => onHover(p)} title={`Second ${p.second}: ${show(value(p))}`}>
              <div style={{ height: `${top ? (value(p) / top) * 100 : 0}%`, background: color, opacity: p.share < 0.95 ? 0.45 : 1 }} />
            </div>
          ))}
        </div>
      </div>
      <div className="load-time muted small"><span>second 1</span><span>second {points.length}</span></div>
    </div>
  )
}

export function LoadChart({ progress, result }: { progress: LoadProgress[]; result: LoadResult | null }) {
  const [hover, setHover] = useState<Point | null>(null)
  const points = result ? fromResult(result) : fromProgress(progress)
  if (points.length === 0) return <p className="empty-note">Waiting for the first second of results…</p>

  const partial = points.some((p) => p.share < 0.95)
  const slowest = points.reduce((a, b) => (b.avgMs > a.avgMs ? b : a))
  const bars = { points, onHover: setHover }

  return (
    <div className="stack">
      {result && result.total > 0 && (
        <p className="small">
          {result.total} passes in {result.durationSec.toFixed(1)} s, about {result.rps.toFixed(0)} per second.{' '}
          {((result.errors / result.total) * 100).toFixed(1)}% failed. Half finished within {formatMs(result.p50Ms)} and 95% within{' '}
          {formatMs(result.p95Ms)}. The slowest second on average was second {slowest.second} ({formatMs(slowest.avgMs)}).
        </p>
      )}
      <p className="small load-readout">
        {hover
          ? `Second ${hover.second}: ${hover.done} finished, ${hover.failed} failed, ${formatMs(hover.avgMs)} on average${hover.share < 0.95 ? ' (part of a second)' : ''}`
          : 'Hover a bar to see that second.'}
      </p>
      <Bars {...bars} title="Passes finished each second" help="Throughput: taller means your server got through more." value={(p) => p.done} show={(v) => String(Math.round(v))} color="#22C55E" />
      <Bars {...bars} title="Average time per pass" help="Latency: shorter is faster. A rising trend means your server is struggling." value={(p) => p.avgMs} show={formatMs} color="#F59E0B" />
      {points.some((p) => p.failed > 0) && (
        <Bars {...bars} title="Failed passes each second" help="Click a request in the list below to see why it failed." value={(p) => p.failed} show={(v) => String(Math.round(v))} color="#EF4444" />
      )}
      {partial && <p className="muted small">A faded bar covers less than a full second, so a low count there is not a slowdown.</p>}
    </div>
  )
}
