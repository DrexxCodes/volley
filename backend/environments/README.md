# environments

Named sets of variables, plus the globals.

Each environment is `<id>.env.json`. Variables marked secret are written to `<id>.secrets.local.json` instead and blanked in the shareable file, so you can commit environments without leaking keys. The workspace `.gitignore` excludes `*.secrets.local.json`.

`globals` is a reserved id and is not listed with the other environments.
