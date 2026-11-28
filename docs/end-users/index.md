# End users

Your first success is a request routed through a live Straw stack. The [quickstart](quickstart.md) takes you from a
fresh clone to a decoded upstream response; it needs no language toolchain or database.

## Choose an interface

All interfaces reach the same Control API listener. Pick the one that fits how your application already talks to
the network:

- **REST request API** — your code already makes HTTP calls and you want explicit control over method, headers, and
  body through the JSON contract: [request API reference](request-api.md).
- **Forward-proxy / CONNECT ingress** — your client or library already supports standard HTTP proxying; Control
  accepts absolute-form requests and HTTP/1.1 CONNECT tunnels on the API port: [proxy ingress](proxy-ingress.md).
- **Go SDK** — a Go application that wants a small client for the request API: [Go SDK](sdk-go.md).
- **Python SDK** — a Python application that wants a client for the request API: [Python SDK](sdk-python.md).
- **CLI** — one-off requests from the terminal, or verifying a deployment without application code: [CLI](cli.md).

## First success

The path is the [quickstart](quickstart.md): start the local stack with `make dev`, then send your first request
through the REST API. When a request you sent yourself comes back as a decoded upstream response, you have reached
first success. From there, switch to the interface above that fits your application; the quickstart ends with links
to the request API, proxy ingress, CLI, and both SDKs.
