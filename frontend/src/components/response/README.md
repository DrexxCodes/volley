# components/response

The response viewer.

- `ResponsePanel.tsx`: empty, loading, error and result states, the status strip and the tabs.
- `BodyView.tsx`: Pretty, Raw and Preview views, search, copy, save, word wrap. Bodies over 1 MB skip highlighting.
- `HeadersView`, `CookiesView`, `TimingView`, `TestsView`, `ConsoleView`, `SentView` (the Request tab), `NetworkView`: one file per tab.

Everything here is read only and takes a `Response` from `types/models.ts`.
