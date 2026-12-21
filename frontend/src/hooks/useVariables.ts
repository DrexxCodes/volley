import { useEffect, useState } from 'react'
import { api } from '../bridge/api'
import type { ResolvedVariable } from '../types/models'
import { useStore } from '../store/createStore'
import { workspaceStore } from '../store/workspace'

// Variables that resolve for a saved request path ('' for drafts).
// Refetches when the environment, globals or tree change.
export function useVariables(path: string): Map<string, ResolvedVariable> {
  const version = useStore(workspaceStore, (s) => s.varsVersion)
  const [map, setMap] = useState<Map<string, ResolvedVariable>>(new Map())
  useEffect(() => {
    let live = true
    api
      .listVariables(path)
      .then((list) => {
        if (!live) return
        setMap(new Map((list ?? []).map((v) => [v.key, v])))
      })
      .catch(() => {
        if (live) setMap(new Map())
      })
    return () => {
      live = false
    }
  }, [path, version])
  return map
}
