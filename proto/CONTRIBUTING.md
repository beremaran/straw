# Contributing to Straw protocols

Protocol changes affect every binding, SDK, and runtime. Open an issue before changing the schema, keep generated
language output out of this repository, and update the conformance fixtures and `CHANGELOG.md` with every contract
change.

Run `make check` before opening a pull request. Pull requests must explain wire compatibility, unknown-value behavior,
and the coordinated downstream versions. Never include credentials, private traffic, or customer data. By
participating, you agree to the [Code of Conduct](../CODE_OF_CONDUCT.md); report vulnerabilities through
[SECURITY.md](../SECURITY.md).

Maintainers use the least-privilege `STRAW_AUTOMATION_TOKEN` secret only for dispatching binding-generation workflows
after a tagged protocol release. Normal CI and contributor pull requests do not require repository secrets.
