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

## Scope

Straw is a self-hosted egress proxy. Reports are in scope for the code in this
repository: the control plane, egress workers, the protocol and its bindings,
and the client SDKs. Reports against third-party components (for example the
bundled TLS client or NATS) are welcome too, but please note whether the issue
lies in Straw's usage of the component or in the component itself, so the
report can be routed correctly.