import { useEffect, useState } from 'react'

// Milliseconds since `start` while `active`, refreshed every 100 ms.
export function useElapsed(start: number, active: boolean): number {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    if (!active) return
    setNow(Date.now())
    const t = setInterval(() => setNow(Date.now()), 100)
    return () => clearInterval(t)
  }, [active, start])
  return active ? Math.max(0, now - start) : 0
}
