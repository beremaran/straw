# Straw

Straw is a self-hosted HTTP/HTTPS egress proxy: applications send requests to Control, and Control assigns them to
registered workers that make the outbound request. This glossary is the shared vocabulary across `proto/`, `server/`,
and `sdks/`.

## Language

### Runtime

**Deployment**:
One installation of Straw — one trust and configuration boundary (ADR 0001). Isolated workloads run separate
deployments.
_Avoid_: tenant, instance

**Control**:
The component that accepts client requests, applies the snapshot, assigns work to workers, and relays frames between
clients and workers.
_Avoid_: gateway, front end, proxy server

**Worker**:
A registered egress process that executes outbound requests on behalf of Control. "Egress" names the same component;
in prose, prefer worker.
_Avoid_: executor, node, agent

### Routing and selection

**Snapshot**:
The immutable, versioned policy for a deployment: routing rules, pools, destination rules, injection policies,
fingerprint profiles, and worker settings.
_Avoid_: config, runtime snapshot

**Runtime config**:
Per-worker lifecycle settings — enabled and draining — that Control publishes to workers and workers acknowledge.
_Avoid_: runtime snapshot (that is the **snapshot**), policy

**Route**:
One entry in the snapshot's routing rules: match conditions that select a target pool for matching requests, with
optional sticky-session TTL and fallback.
_Avoid_: rule, routing rule

**Pool**:
A named group of eligible workers in a snapshot; declares executor type, tags, geographic and IP-type constraints,
degraded-worker tolerance, and optionally an upstream proxy.
_Avoid_: fleet, cluster

**Executor**:
The kind of work a pool's workers perform; only one type exists today, egress.
_Avoid_: worker (that is an instance)

**Ingress mode**:
How a client talks to Control: the REST request API, absolute-form HTTP proxy requests, or CONNECT tunnels.
_Avoid_: interface, endpoint

**Request mode**:
What Control asks a worker to execute: decoded HTTP semantics, or a raw opaque tunnel.
_Avoid_: ingress mode (that is client-facing)

**Sticky session**:
A client-provided identifier that pins subsequent matching requests to the same worker for a route-configured TTL; if
the pinned worker is unavailable, fallback behavior is route-controlled.
_Avoid_: session bare — that word belongs to **registration session**

**Registration session**:
The identity Control issues to a worker at registration; under HA it is fenced in shared runtime state so every
Control routes against the same fleet.
_Avoid_: session bare, sticky session

### Destination policy

**Destination**:
What a client asks for: the request's hostname or literal IP, before resolution.
_Avoid_: upstream, target, backend

**Target**:
The resolved host and port a worker actually dials for one request.
_Avoid_: upstream, backend

**Destination rule**:
A snapshot entry matching a destination pattern (host, host suffix, CNAME suffix, CIDR, IP, private range, or
metadata address) with action deny or allow_override. Control pre-checks literal targets; Egress enforces resolved
addresses authoritatively at dial time.
_Avoid_: deny rule, block rule

**Resolution mode**:
How a destination's address is obtained: direct-local (the worker resolves and validates locally) or trusted
upstream-proxy remote (the provider owns resolution and the operator acknowledges the lost enforcement).
_Avoid_: DNS mode, routing mode

**Upstream proxy**:
A provider-operated CONNECT gateway that a pool can route outbound traffic through; workers claim it at registration
and Control attaches per-request instructions.
_Avoid_: gateway, egress proxy (that is Straw itself)

### Worker lifecycle

**Assignment**:
The dispatch of one request from Control to one worker; the worker acknowledges with accept or typed rejection, and
the assignment scopes subsequent frames, receipts, and cancellation.
_Avoid_: dispatch, routing decision

**Draining**:
A worker mode in which it accepts no new assignments and completes in-flight work; set at registration or by runtime
config.
_Avoid_: stopping, shutting down

**Degraded**:
A worker state in which the worker receives assignments only for pools that explicitly allow degraded workers.
Reserved: no live transition produces this state today.

### Request execution

**Replayable**:
A request property marking it as retryable by Control on assignment rejection before the first response byte reaches
the client; safe by default for GET, HEAD, and OPTIONS, opt-in otherwise.
_Avoid_: idempotent (related but not identical)

**Fingerprint profile**:
A named TLS client fingerprint from the pinned catalogue that a worker presents to the destination; an empty
instruction selects the baseline profile.
_Avoid_: TLS profile

**Injection policy**:
An ordered group of header operations — set, append, remove — applied to the outbound request before it leaves the
worker.

### Protocol and transport

**Envelope**:
The NATS message wrapper carrying request identity, deadline, protocol version, and exactly one payload: a lifecycle
message or a stream frame.
_Avoid_: message bare, packet

**Credit**:
Byte-based flow control between Control and worker bounding in-flight upload and download data.
_Avoid_: backpressure, quota

### Receipts

**Receipt**:
A durable, expiring record in object storage of a verified request or response body: declared size, SHA-256, parts,
and lifecycle state from uploading through consumed.
_Avoid_: archive, capture

**Body reference**:
The short-lived pointer Control sends to a worker instead of body frames when receipt transport is on; the worker
downloads through an assignment-scoped signed URL and verifies size and SHA-256 before use.
_Avoid_: body URL (that is the capability inside the reference)
