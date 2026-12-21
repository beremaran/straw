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

The request API uses a single deployment bearer token, read from the
`STRAW_AUTH_TOKEN` environment variable. Clients send it as
`Authorization: Bearer <token>` (or `Proxy-Authorization` for the proxy
ingress). Control compares the token in constant time against a stored
hash. If `STRAW_AUTH_TOKEN` is unset, Control logs a warning and serves
the request API without authentication; the local development stack relies
on this, and the production Compose file requires the variable to be set.
This is a deployment-wide credential, not a per-client identity. Scoped
identities are tracked separately.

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