# components/sidebar

The left panel with two tabs.

- `Sidebar.tsx`: the tab switcher (Collections or History, remembered between runs).
- `CollectionTree.tsx`: collections, folders and requests. Expand and collapse, filter box, right click menu, drag and drop to move.
- `treeActions.ts`: the async work behind the menu (create, rename, duplicate, delete, move, export). Open tabs are kept in step when paths change.
- `HistoryList.tsx`: sent requests, newest first, grouped by day. Click one to open it as a new draft tab.

The tree only shows what `store/workspace.ts` holds. After any change call `refreshTree()`.
