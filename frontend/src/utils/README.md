# utils

Pure helper functions with no React in them.

- `url.ts`: splitting URLs and the URL and params sync (the URL is the source of truth, disabled params are kept in the table).
- `requestOps.ts`: edits to a request that keep url and params consistent.
- `keyvalue.ts`, `defaults.ts`, `tree.ts`: row helpers, default objects and normalizers, tree lookups.
- `highlight.ts`, `markdown.ts`: tiny tokenizers that produce escaped HTML.
- `format.ts`, `download.ts`, `storage.ts`, `id.ts`: formatting, file download and clipboard, safe localStorage, ids.
