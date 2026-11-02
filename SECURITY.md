# Security policy

Straw is pre-1.0. Security fixes apply to the default branch and latest supported tag. Older versions may be asked to
upgrade before receiving a fix.

## Report a vulnerability

Do not open a public issue. Email berke@kwilabs.com with:

- the affected project, version, or commit;
- the component and deployment assumptions;
- reproduction steps or a proof of concept;
- the impact you believe is possible;
- any suggested mitigation.

Do not include real credentials, private traffic, or data belonging to others. You should receive an acknowledgement
within five business days. The maintainer will coordinate validation, remediation, disclosure timing, and credit with
you. Allow a reasonable remediation window before public disclosure.

If a credential reaches Git history, revoke or rotate it first. Preserve private incident evidence and coordinate
before considering a history rewrite.

## Deployment responsibility

Straw can originate requests to network destinations. Operators must authenticate and encrypt Control access, secure
NATS, restrict service listeners, manage outbound network policy, and isolate deployments with different trust
requirements. See the [deployment security guide](server/docs/public/security.md).
