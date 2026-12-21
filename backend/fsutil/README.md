# fsutil

Small file helpers shared by the disk-backed stores.

- Atomic writes (temp file plus rename), so a crash never leaves half a file.
- Stable, indented JSON without HTML escaping, so files diff cleanly in git.
- `Slug` and `UniqueName` for readable file names.
- `SafeJoin` joins a user supplied relative path onto a root and rejects anything that would escape it.
