// Minimal inline SVG line chart. Each series is scaled to its own max so
// values with different units (requests per second, milliseconds) can share it.
export interface ChartSeries {
  label: string
  color: string
  values: number[]
}

export function LineChart({ series, height = 120 }: { series: ChartSeries[]; height?: number }) {
  const w = 600
  const pad = 6
  const n = Math.max(0, ...series.map((s) => s.values.length))
  if (n < 2) return <div className="chart-empty muted small">Waiting for data...</div>
  const x = (i: number) => pad + (i / (n - 1)) * (w - pad * 2)
  return (
    <div className="chart">
      <svg viewBox={`0 0 ${w} ${height}`} width="100%" height={height} preserveAspectRatio="none" role="img" aria-label="Line chart">
        {[0.25, 0.5, 0.75].map((f) => (
          <line key={f} x1={0} x2={w} y1={height * f} y2={height * f} className="chart-grid" />
        ))}
        {series.map((s) => {
          const max = Math.max(1e-9, ...s.values)
          const pts = s.values.map((v, i) => `${x(i).toFixed(1)},${(height - pad - (v / max) * (height - pad * 2)).toFixed(1)}`).join(' ')
          return <polyline key={s.label} points={pts} fill="none" stroke={s.color} strokeWidth={2} strokeLinejoin="round" vectorEffect="non-scaling-stroke" />
        })}
      </svg>
      <div className="chart-legend">
        {series.map((s) => (
          <span key={s.label}>
            <i style={{ background: s.color }} /> {s.label} (max {Math.round(Math.max(0, ...s.values) * 10) / 10})
          </span>
        ))}
      </div>
    </div>
  )
}
