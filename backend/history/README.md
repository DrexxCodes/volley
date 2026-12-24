# history

A capped list of sent requests, newest first, stored in `history.json` in the OS config folder (not in the workspace). It keeps the request, status, time and size, never the response body.

Requests are stored as sent, so they can contain tokens. Clear the history from the sidebar if that matters to you. A limit of 0 turns history off.

`Since` and `Merge` exist for cloud sync: entries recorded after a time are pushed, and entries pulled from another computer are merged by id.
