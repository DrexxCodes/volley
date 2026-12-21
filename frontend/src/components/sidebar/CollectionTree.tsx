import { useMemo, useState } from 'react'
import type { DragEvent } from 'react'
import type { TreeNode } from '../../types/models'
import { useStore } from '../../store/createStore'
import { openRequest, tabsStore } from '../../store/tabs'
import { openModal, toggleExpanded, uiStore } from '../../store/ui'
import { workspaceStore } from '../../store/workspace'
import { filterTree, isUnder } from '../../utils/tree'
import { ContextMenu } from '../common/ContextMenu'
import type { MenuItem } from '../common/ContextMenu'
import { Icon } from '../common/Icon'
import { MethodBadge } from '../common/Badge'
import {
  deleteNode,
  duplicateNode,
  exportNode,
  moveNode,
  newCollection,
  newFolder,
  newRequestIn,
  openFolderSettings,
  renameNode,
} from './treeActions'

interface MenuState {
  x: number
  y: number
  node: TreeNode
}

export function CollectionTree() {
  const tree = useStore(workspaceStore, (s) => s.tree)
  const expanded = useStore(uiStore, (s) => s.expanded)
  const tabs = useStore(tabsStore, (s) => s.tabs)
  const activeId = useStore(tabsStore, (s) => s.activeId)
  const [q, setQ] = useState('')
  const [menu, setMenu] = useState<MenuState | null>(null)
  const [dropTarget, setDropTarget] = useState('')

  const nodes = useMemo(() => filterTree(tree, q), [tree, q])
  const activePath = tabs.find((t) => t.id === activeId)?.path ?? ''
  const filtering = q.trim() !== ''

  const menuItems = (node: TreeNode): MenuItem[] => {
    if (node.type === 'request') {
      return [
        { label: 'Rename', onClick: () => renameNode(node) },
        { label: 'Duplicate', onClick: () => void duplicateNode(node) },
        { label: 'Run', onClick: () => openModal({ type: 'runner', path: node.path }) },
        { label: 'Load test', onClick: () => openModal({ type: 'loadtest', path: node.path }) },
        { separator: true, label: '' },
        { label: 'Delete', danger: true, onClick: () => deleteNode(node) },
      ]
    }
    return [
      { label: 'New request', onClick: () => void newRequestIn(node) },
      { label: 'New folder', onClick: () => newFolder(node) },
      { separator: true, label: '' },
      { label: 'Rename', onClick: () => renameNode(node) },
      { label: 'Duplicate', onClick: () => void duplicateNode(node) },
      { label: 'Run', onClick: () => openModal({ type: 'runner', path: node.path }) },
      { label: 'Export as Volley JSON', onClick: () => void exportNode(node, 'volley') },
      { label: 'Export as Postman JSON', onClick: () => void exportNode(node, 'postman') },
      { label: 'Settings', onClick: () => openFolderSettings(node) },
      { separator: true, label: '' },
      { label: 'Delete', danger: true, onClick: () => deleteNode(node) },
    ]
  }

  const onDrop = (e: DragEvent, target: TreeNode) => {
    e.preventDefault()
    setDropTarget('')
    const src = e.dataTransfer.getData('text/volley-path')
    if (!src || target.type === 'request') return
    if (isUnder(target.path, src)) return // cannot move into itself
    const parent = src.includes('/') ? src.slice(0, src.lastIndexOf('/')) : ''
    if (parent === target.path) return
    void moveNode(src, target.path)
  }

  const renderNode = (node: TreeNode, depth: number) => {
    const isContainer = node.type !== 'request'
    const open = filtering || expanded[node.path] === true
    return (
      <div key={node.path}>
        <div
          className={
            'tree-row' +
            (node.path === activePath ? ' active' : '') +
            (dropTarget === node.path ? ' drop' : '')
          }
          style={{ paddingLeft: 8 + depth * 14 }}
          draggable
          role="treeitem"
          aria-expanded={isContainer ? open : undefined}
          tabIndex={0}
          onClick={() => (isContainer ? toggleExpanded(node.path) : void openRequest(node.path))}
          onKeyDown={(e) => {
            if (e.key === 'Enter') isContainer ? toggleExpanded(node.path) : void openRequest(node.path)
          }}
          onContextMenu={(e) => {
            e.preventDefault()
            setMenu({ x: e.clientX, y: e.clientY, node })
          }}
          onDragStart={(e) => {
            e.dataTransfer.setData('text/volley-path', node.path)
            e.dataTransfer.effectAllowed = 'move'
          }}
          onDragOver={(e) => {
            if (!isContainer) return
            e.preventDefault()
            setDropTarget(node.path)
          }}
          onDragLeave={() => setDropTarget('')}
          onDrop={(e) => onDrop(e, node)}
        >
          {isContainer ? (
            <span className="tree-chevron">
              <Icon name={open ? 'chevron-down' : 'chevron-right'} size={12} />
            </span>
          ) : (
            <span className="tree-chevron" />
          )}
          {node.type === 'request' ? (
            <MethodBadge method={node.method ?? 'GET'} kind={node.kind} />
          ) : (
            <Icon name={node.type === 'collection' ? 'collection' : 'folder'} size={14} className="tree-icon" />
          )}
          <span className="tree-name">{node.name}</span>
        </div>
        {isContainer && open && (node.children ?? []).map((c) => renderNode(c, depth + 1))}
      </div>
    )
  }

  return (
    <div className="tree-wrap">
      <div className="side-tools">
        <div className="search-box">
          <Icon name="search" size={13} />
          <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Filter" aria-label="Filter collections" />
        </div>
        <button type="button" className="btn btn-sm" onClick={newCollection}>
          <Icon name="plus" size={13} /> New collection
        </button>
      </div>
      <div className="tree" role="tree">
        {nodes.length === 0 ? (
          <p className="empty-note pad">
            {filtering ? 'No matches.' : 'No collections yet. Create one, or import from cURL, Postman, Insomnia or OpenAPI.'}
          </p>
        ) : (
          nodes.map((n) => renderNode(n, 0))
        )}
      </div>
      {menu && <ContextMenu x={menu.x} y={menu.y} items={menuItems(menu.node)} onClose={() => setMenu(null)} />}
    </div>
  )
}
