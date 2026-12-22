# Security policy

## Reporting a vulnerability

Please do not report security vulnerabilities through public GitHub issues,
pull requests, or discussion threads.

Use GitHub's private vulnerability reporting instead: open the
[Security tab](https://github.com/beremaran/straw/security/advisories) of this
repository and choose **"Report a vulnerability"**. This opens a private
advisory that only you and the maintainers can see. If that tab is not
available, contact the maintainer (`@beremaran`) through GitHub and ask for a
private channel before sharing details.

Include, as far as you are able:

- A description of the issue and its impact.
- Steps to reproduce, or a proof-of-concept, against a specific version or
  commit.
- The version, configuration, and deployment shape you observed it in.

## What to expect

- You can expect an acknowledgement and, once the report is triaged, an initial
  assessment.
- We will keep you updated on the progress of a fix and coordinate disclosure
  timing with you where possible.
- We ask that you give maintainers a reasonable opportunity to ship a fix before
  any public disclosure.

## Trust boundary

Control is the trust boundary. Clients reach Control over the REST API
(`:8080` by default) or the HTTP/HTTPS proxy ingress; Control is the only
component that decides whether a request is allowed. Egress workers are
trusted: they receive work from Control over NATS and make the outbound
call, and they do not accept requests directly. Treat the NATS bus and the
Control process as inside the trust boundary, and the destination hosts
Control dispatches to as untrusted. The shipped production stack binds
Control's ports to loopback and puts NATS on an internal network; do not
expose NATS or the metrics port publicly.

## Authentication

Control uses two distinct bearer identities, each read from an environment
variable and compared in constant time against a stored hash. The
deployment identity (`STRAW_AUTH_TOKEN`) has the `deployment` scope and is
the only identity accepted by the request API, the proxy ingress, and
receipts. The admin identity (the variable named by
`control.runtime_admin.token_env`, default `STRAW_ADMIN_TOKEN`) has the
`admin` scope and is the only identity accepted by `/api/v1/admin/*`. A
token presented outside its scope is rejected the same way as a wrong
token. Startup fails when a required token is empty or blank, including
when runtime administration is enabled and its admin token is missing, so
there is no unauthenticated mode. The credential set is built once at
startup, so rotating a token requires restarting Control. The local
development stacks set the fixed development token `local-dev-token`; do
not reuse it outside local development.

The proxy ingress accepts either Bearer or Basic proxy authentication.
For Basic, the password is the deployment token and the username is
ignored. The request API, receipts, and admin API remain Bearer-only.

Control does not rate-limit or enforce quotas. The recorded decision is
that Control is trusted-network-only: bind it to loopback (as the
production Compose file does) or place it behind a trusted reverse proxy
that enforces rate limits. Do not expose Control directly to untrusted
clients.

## Destination policy

Authentication alone does not authorise a destination. Before dispatch,
Control evaluates destination policy from the active configuration
snapshot: rules by host, host suffix, IP, CIDR, CNAME suffix, metadata IP,
or private range, with `deny` and `allow_override` actions. Literal IP
targets in the built-in denied prefixes and known cloud metadata addresses
are refused regardless of configured rules. Deployments that expose
Control to untrusted clients should set explicit deny rules and verify
that the default snapshot matches their threat model, since the built-in
default only routes to the `default` executor pool.

## Scope

Straw is a self-hosted egress proxy. Reports are in scope for the code in this
repository: the control plane, egress workers, the protocol and its bindings,
and the client SDKs. Reports against third-party components (for example the
bundled TLS client or NATS) are welcome too, but please note whether the issue
lies in Straw's usage of the component or in the component itself, so the
report can be routed correctly.