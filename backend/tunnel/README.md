# tunnel

The desktop agent. `client.go` dials the relay, keeps the connection alive with backoff, receives requests for the public name and forwards them to the local port.

Rules the user sets (extra headers, header removal, user agent, host header, timeout) are applied here. The timeout is clamped to the plan. The local target must be a loopback address. A generated name is kept across reconnects.

`wire/` is the protocol and a small RFC 6455 WebSocket written with the standard library only.
