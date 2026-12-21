# components/common

Small building blocks that the rest of the UI shares. They know nothing about
requests or the backend, they only take props.

Main files:

- `Icon.tsx`: inline SVG icons by name (no icon pack).
- `Badge.tsx`: method badge, status badge, pills and count bubbles.
- `Spinner.tsx`, `Select.tsx`, `Tabs.tsx`: basic controls.
- `KeyValueTable.tsx`: the key/value editor used by params, headers, forms and environments.
- `CodeArea.tsx`: monospace textarea where Tab inserts two spaces.
- `VarInput.tsx`: single line input that colors `{{variables}}` using a mirror div.
- `ContextMenu.tsx`: right click menu positioned inside the window.
- `Toasts.tsx`: renders the toast stack from `store/toasts.ts`.

Conventions: every button is a real `<button>`, inputs get an `aria-label`,
and styling lives in `styles/` (class names are plain, no CSS modules).
