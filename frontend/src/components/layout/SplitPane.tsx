import { useRef } from 'react'
import type { PointerEvent, ReactNode } from 'react'

interface Props {
  vertical: boolean // true: second pane below the first. false: side by side.
  ratio: number // size of the first pane as a fraction, 0.15 to 0.85
  onRatio: (r: number) => void
  first: ReactNode
  second: ReactNode
}

// Two panes with a draggable divider. While dragging we read the container
// rect on every move, so the ratio always follows the pointer exactly.
export function SplitPane({ vertical, ratio, onRatio, first, second }: Props) {
  const box = useRef<HTMLDivElement | null>(null)

  const onDown = (e: PointerEvent<HTMLDivElement>) => {
    e.preventDefault()
    const target = e.currentTarget
    target.setPointerCapture(e.pointerId)
    const move = (ev: globalThis.PointerEvent) => {
      const el = box.current
      if (!el) return
      const r = el.getBoundingClientRect()
      const raw = vertical ? (ev.clientY - r.top) / r.height : (ev.clientX - r.left) / r.width
      onRatio(Math.min(0.85, Math.max(0.15, raw)))
    }
    const up = () => {
      target.removeEventListener('pointermove', move)
      target.removeEventListener('pointerup', up)
      target.removeEventListener('pointercancel', up)
    }
    target.addEventListener('pointermove', move)
    target.addEventListener('pointerup', up)
    target.addEventListener('pointercancel', up)
  }

  const pct = ratio * 100
  return (
    <div ref={box} className={'split ' + (vertical ? 'split-v' : 'split-h')}>
      <div className="split-pane" style={{ flexBasis: pct + '%' }}>
        {first}
      </div>
      <div
        className="split-handle"
        role="separator"
        aria-orientation={vertical ? 'horizontal' : 'vertical'}
        onPointerDown={onDown}
        onDoubleClick={() => onRatio(0.5)}
      />
      <div className="split-pane" style={{ flexBasis: 100 - pct + '%' }}>
        {second}
      </div>
    </div>
  )
}
