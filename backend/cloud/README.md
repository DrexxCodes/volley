# cloud

The desktop side of the optional Volley account. Volley is offline first: none of this runs until the user links an account in Remote.

```
config.go   cloud.json in the config folder (device token, endpoints, cached plan), owner-only file mode
client.go   HTTP helper, account status with an offline fallback, region list
link.go     device-code login: ask for a code, open the browser, poll until approved; unlink
remote.go   run one prepared request from several regions at once (talks to the workers)
sync.go     push and pull records (history, remote runs) with last-write-wins
plan/       helpers and the factory limits of the three tiers
```

## Link flow

1. `StartLink` asks `/api/device/start` for a code and opens the approval page.
2. The user signs in on the website and approves this device.
3. `poll` receives a device token and stores it in `cloud.json`.

The device token is the only credential kept here, and it can be revoked from the website at any time. Passwords never touch the desktop app.

## Offline behaviour

`Status` falls back to the cached plan when the server is unreachable and sets `Offline`. A `401` means the token was revoked, so the link is cleared. Sync and remote runs report their error and the rest of the app keeps working.

## Server contract

| Endpoint | Used by |
| --- | --- |
| `POST /api/device/start`, `POST /api/device/poll` | link |
| `GET /api/device/me`, `POST /api/device/revoke` | status, unlink |
| `GET /api/regions` | regions |
| `POST /api/sync/push`, `GET /api/sync/pull` | sync |
| `POST <worker>/v1/run` | remote runs |

The tunnel itself is in `backend/tunnel`.
