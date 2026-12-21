# store

Small global stores built on `createStore.ts` (a `useSyncExternalStore` wrapper). Components read with `useStore(store, selector)`; selectors must return stable values such as a single field.

- `workspace.ts`: collection tree, environments, globals, settings, history, app info. Has the refresh functions.
- `tabs.ts`: open request tabs, dirty tracking (JSON compare against a saved snapshot), send, cancel, save, and path remapping after renames and moves.
- `ui.ts`: modal stack, sidebar width and state, expanded tree nodes, split ratio. Small prefs persist to localStorage.
- `toasts.ts`: `toast.success`, `toast.error`, `toast.info`.
- `streams.ts`: WebSocket and SSE sessions keyed by tab id, fed by the `stream:event` backend event.

Rule of thumb: components call actions exported from these files, they never call the backend for tab or workspace state directly.
