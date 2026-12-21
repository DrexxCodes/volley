import { useEffect } from 'react'
import { useStore } from '../store/createStore'
import { workspaceStore } from '../store/workspace'

// Applies settings.theme (system follows the OS and reacts to changes) and
// settings.fontSize to the root element.
export function useTheme(): void {
  const theme = useStore(workspaceStore, (s) => s.settings.theme)
  const fontSize = useStore(workspaceStore, (s) => s.settings.fontSize)

  useEffect(() => {
    const root = document.documentElement
    const mq = window.matchMedia('(prefers-color-scheme: dark)')
    const apply = () => {
      const resolved = theme === 'system' ? (mq.matches ? 'dark' : 'light') : theme
      root.setAttribute('data-theme', resolved)
    }
    apply()
    if (theme !== 'system') return
    mq.addEventListener('change', apply)
    return () => mq.removeEventListener('change', apply)
  }, [theme])

  useEffect(() => {
    document.documentElement.style.fontSize = (fontSize > 0 ? fontSize : 13) + 'px'
  }, [fontSize])
}
