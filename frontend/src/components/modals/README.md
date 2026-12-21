# components/modals

Dialogs. `ModalHost.tsx` renders the stack kept in `store/ui.ts` (open one with `openModal`, or use `confirmDialog` and `promptDialog`). It also handles Esc and scroll lock. `Modal.tsx` is the shared frame (backdrop click closes).

Files: `SettingsModal`, `EnvironmentsModal`, `ImportModal`, `SnippetModal`, `RunnerModal`, `LoadTestModal`, `MockModal`, `FolderSettingsModal`, `SaveRequestModal`, `SchemaModal`, `ConfirmDialog`, `PromptDialog`.
