// Actions behind the collection tree context menu.
import { api } from '../../bridge/api'
import type { ExportFormat, TreeNode } from '../../types/models'
import { detachPaths, openRequest, reloadIfClean, remapPaths } from '../../store/tabs'
import { errMsg, toast } from '../../store/toasts'
import { confirmDialog, openModal, promptDialog, toggleExpanded } from '../../store/ui'
import { refreshTree } from '../../store/workspace'
import { newRequest } from '../../utils/defaults'
import { downloadText } from '../../utils/download'

export function newCollection(): void {
  promptDialog({
    title: 'New collection',
    label: 'Collection name',
    confirmLabel: 'Create',
    onSubmit: async (name) => {
      try {
        const node = await api.createCollection(name)
        await refreshTree()
        toggleExpanded(node.path, true)
      } catch (e) {
        toast.error(errMsg(e))
      }
    },
  })
}

export function newFolder(parent: TreeNode): void {
  promptDialog({
    title: 'New folder',
    label: 'Folder name',
    confirmLabel: 'Create',
    onSubmit: async (name) => {
      try {
        await api.createFolder(parent.path, name)
        toggleExpanded(parent.path, true)
        await refreshTree()
      } catch (e) {
        toast.error(errMsg(e))
      }
    },
  })
}

export async function newRequestIn(parent: TreeNode): Promise<void> {
  try {
    const node = await api.createRequest(parent.path, newRequest('http', 'New Request'))
    toggleExpanded(parent.path, true)
    await refreshTree()
    await openRequest(node.path)
  } catch (e) {
    toast.error(errMsg(e))
  }
}

export function renameNode(node: TreeNode): void {
  promptDialog({
    title: 'Rename',
    label: 'New name',
    initial: node.name,
    confirmLabel: 'Rename',
    onSubmit: async (name) => {
      try {
        const next = await api.renameNode(node.path, name)
        remapPaths(node.path, next.path)
        await refreshTree()
        if (node.type === 'request') await reloadIfClean(next.path)
      } catch (e) {
        toast.error(errMsg(e))
      }
    },
  })
}

export async function duplicateNode(node: TreeNode): Promise<void> {
  try {
    await api.duplicateNode(node.path)
    await refreshTree()
  } catch (e) {
    toast.error(errMsg(e))
  }
}

export function deleteNode(node: TreeNode): void {
  confirmDialog({
    title: 'Delete ' + node.type,
    message:
      'Delete "' + node.name + '"' + (node.type === 'request' ? '' : ' and everything inside it') + '? This cannot be undone.',
    confirmLabel: 'Delete',
    danger: true,
    onConfirm: async () => {
      try {
        await api.deleteNode(node.path)
        detachPaths(node.path)
        await refreshTree()
      } catch (e) {
        toast.error(errMsg(e))
      }
    },
  })
}

export async function exportNode(node: TreeNode, format: ExportFormat): Promise<void> {
  try {
    const f = await api.exportCollection(node.path, format)
    downloadText(f.content, f.fileName, f.mimeType || 'application/json')
    toast.success('Exported ' + f.fileName)
  } catch (e) {
    toast.error(errMsg(e))
  }
}

export async function moveNode(path: string, target: string): Promise<void> {
  try {
    const next = await api.moveNode(path, target)
    remapPaths(path, next.path)
    toggleExpanded(target, true)
    await refreshTree()
  } catch (e) {
    toast.error(errMsg(e))
  }
}

export function openFolderSettings(node: TreeNode): void {
  openModal({ type: 'folder', path: node.path })
}
