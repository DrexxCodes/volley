# components/request

Everything on the request side of the main area.

- `RequestTabs.tsx`: the tab bar (middle click closes, "+" menu for HTTP, GraphQL, WebSocket, SSE).
- `RequestEditor.tsx`: name, URL row, Send/Connect button and the sub tabs.
- `UrlBar.tsx`: method and URL input with `{{variable}}` coloring, and cURL paste detection.
- Sub tabs: `ParamsTab`, `HeadersTab`, `BodyTab` (+ `MultipartTable`), `AuthTab` (+ `OAuth2Form`), `ScriptsTab`, `TestsTab`, `CapturesTab`, `RequestSettingsTab`, `DocsTab`.
- `StreamPanel.tsx`: message log and composer for WebSocket and SSE.

Each sub tab gets the request and an `update(fn)` function (see `types.ts`). Never mutate the request, always return a new one.
