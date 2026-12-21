# Workspace format

Everything you create is plain JSON, so you can read it, review it and commit it.

Default workspace: `~/Volley` (change it in Settings).

```
Volley/
  .gitignore                     created once, excludes secrets and local state
  mock.json                      mock server routes
  environments/
    globals.env.json
    staging.env.json
    staging.secrets.local.json   secret values (ignored by git)
  collections/
    my-api/                      one folder per collection
      collection.json            name, description, headers, variables, auth
      users/                     folders can nest
        folder.json
        get-user.request.json    one file per request
```

Settings (`settings.json`) and history (`history.json`) are kept in the OS config folder, for example `%AppData%/Volley` on Windows, `~/Library/Application Support/Volley` on macOS and `~/.config/Volley` on Linux.

## Rules

- A request or folder is identified by its path relative to `collections/`, for example `my-api/users/get-user.request.json`.
- Order in the sidebar comes from the `seq` field. Folders are listed before requests.
- Renaming in the app renames the file or folder to match, so git sees a rename.
- Writes are atomic and JSON is indented with two spaces and a trailing newline, so diffs stay small.
- Inheritance: a request uses the nearest parent's auth when set to "inherit", and gets the headers and variables of every parent (the request wins, then the nearest folder, then the collection).

## Secrets

Mark an environment variable as secret and its value is written to `<env>.secrets.local.json` only. The shareable `<env>.env.json` keeps the variable name with an empty value, so teammates see which values they need to fill in.

Auth tokens typed directly into a request, folder or collection are stored in that JSON file. Use a variable (for example `{{token}}`) and keep the value in a secret environment variable when the workspace is shared.
