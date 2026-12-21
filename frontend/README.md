# Volley frontend

The React + TypeScript user interface of Volley, a local desktop API testing client. It runs inside the Wails shell and talks to the Go backend only through `src/bridge/api.ts`.

## Stack

React 19, TypeScript (strict), Vite 7. There are no other runtime dependencies: the store, icons, JSON highlighting and charts are all written in this folder.

## Commands

- `npm install` once.
- `npm run dev` starts Vite on port 5173 (use `wails dev` to also get the backend).
- `npm run typecheck` runs `tsc --noEmit`.
- `npm run build` type checks and builds into `dist/`.

## Layout of `src/`

- `main.tsx`, `App.tsx`: entry points. `App` shows a friendly message when the backend is missing.
- `bridge/`: the only module that calls the backend (do not edit casually).
- `types/`: TypeScript mirror of the Go models.
- `store/`: tiny `useSyncExternalStore` stores (workspace, tabs, ui, toasts, streams).
- `hooks/`, `utils/`: small helpers.
- `components/`: layout, sidebar, request, response, modals and common building blocks.
- `styles/`: plain CSS with variables.
- `assets/`: Volley logos and icon.

Every folder has its own README with more detail.
