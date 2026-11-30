# Go `straw.v1` bindings

`straw.pb.go` is generated and must never be edited manually. Since `80f0b88`, the hand-written validation, registration payload construction, signing, and verification helpers live in `server/internal/egress` and `sdks/go/egress`; this package is the generated binding plus `contract_test.go` and `fixture_test.go`.
