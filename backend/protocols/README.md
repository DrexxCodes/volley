# protocols

The streaming request kinds.

- `wsclient.go` a small RFC 6455 WebSocket client on the standard library: handshake, masking, fragmentation, ping/pong and close, with a 32 MB message limit.
- `hub.go` the session manager. Sessions are started in the background and reported as `stream:event` events (`open`, `message`, `close`, `error`). It also contains the Server-Sent Events reader.

Binary WebSocket messages sent from the UI are hex (optionally `0x` prefixed) or base64. A string made only of hex digits is read as hex.

The WebSocket client dials directly and does not use the proxy setting yet.
