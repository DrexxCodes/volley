# collections

The file-based collections store. A collection is a folder of JSON files, so it diffs and merges well in git.

- `store.go` tree listing, create, rename, duplicate, move, delete, save, plus `Chain` (the inheritance chain used for headers, auth and variables) and `Flatten` (requests in run order).
- `bundle.go` converts a collection to and from the portable `models.Bundle` used by import, export and duplicate.

Nodes are identified by their slash separated path, for example `my-api/users/get-user.request.json`. All paths are checked so nothing can escape the collections folder. Layout details are in [docs/WORKSPACE-FORMAT.md](../../docs/WORKSPACE-FORMAT.md).
