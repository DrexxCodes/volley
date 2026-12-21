# styles

Plain CSS with variables. No CSS modules and no preprocessor.

- `theme.css`: color tokens for dark (default) and light. The theme is chosen by `data-theme` on the `<html>` element, set by `hooks/useTheme.ts`.
- `global.css`: resets, base controls (buttons, inputs, selects), layout shell, scrollbars.
- `components.css`: shared pieces such as tabs, badges, key/value tables, menus, toasts.
- `request.css`: the request editor and the stream panel.
- `response.css`: the response viewer.
- `modals.css`: the modal frame and the content of individual modals.

Conventions: use the variables from `theme.css` for every color, keep class names short and descriptive, and add new rules to the file that matches the area.
