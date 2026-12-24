# wire

- `ws.go`: minimal WebSocket client and server (`Dial`, `Upgrade`), ping, idle timeout per frame.
- `proto.go`: the `Msg` envelope (JSON, bodies in base64) and message types `hello, ready, rules, req, res, log, error, ping, pong`.

Both the agent and the relay import this package, so the two sides cannot drift apart.
