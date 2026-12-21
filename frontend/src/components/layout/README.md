# components/layout

The frame of the app: everything that is always on screen.

- `AppShell.tsx`: puts the top bar, resizable sidebar, tab bar, request/response split and footer together.
- `TopBar.tsx`: logo, environment picker, Import, Runner, Load Test, Mock Server, layout, theme and settings buttons.
- `Footer.tsx`: workspace path, active environment, the Drexx Technologies credit and the app version.
- `SplitPane.tsx`: two panes with a draggable divider (pointer capture, ratio clamped between 15% and 85%, double click resets to 50%).

Layout direction comes from `settings.layoutVertical`. The split ratio and sidebar width are remembered in localStorage by `store/ui.ts`.
