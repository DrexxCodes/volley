import type { TreeNode } from '../types/models'

export function findNode(nodes: TreeNode[], path: string): TreeNode | null {
  for (const n of nodes) {
    if (n.path === path) return n
    const hit = findNode(n.children ?? [], path)
    if (hit) return hit
  }
  return null
}

export function parentPath(path: string): string {
  const i = path.lastIndexOf('/')
  return i < 0 ? '' : path.slice(0, i)
}

export interface PathOption {
  path: string
  label: string
  type: TreeNode['type']
  node: TreeNode
}

function walk(
  nodes: TreeNode[],
  prefix: string,
  accept: (n: TreeNode) => boolean,
  out: PathOption[],
): void {
  for (const n of nodes) {
    const label = prefix ? prefix + ' / ' + n.name : n.name
    if (accept(n)) out.push({ path: n.path, label, type: n.type, node: n })
    walk(n.children ?? [], label, accept, out)
  }
}

export function listContainers(nodes: TreeNode[]): PathOption[] {
  const out: PathOption[] = []
  walk(nodes, '', (n) => n.type !== 'request', out)
  return out
}

export function listRunnable(nodes: TreeNode[]): PathOption[] {
  const out: PathOption[] = []
  walk(nodes, '', () => true, out)
  return out
}

export function listRequests(nodes: TreeNode[]): PathOption[] {
  const out: PathOption[] = []
  walk(nodes, '', (n) => n.type === 'request', out)
  return out
}

// Keeps nodes whose name matches, plus ancestors of matches. A matching
// container keeps all of its children.
export function filterTree(nodes: TreeNode[], q: string): TreeNode[] {
  const needle = q.trim().toLowerCase()
  if (needle === '') return nodes
  const out: TreeNode[] = []
  for (const n of nodes) {
    const self = n.name.toLowerCase().includes(needle)
    if (self && n.type !== 'request') {
      out.push(n)
      continue
    }
    const kids = filterTree(n.children ?? [], q)
    if (self || kids.length > 0) out.push({ ...n, children: self ? (n.children ?? []) : kids })
  }
  return out
}

export function isUnder(path: string, ancestor: string): boolean {
  return path === ancestor || path.startsWith(ancestor + '/')
}
