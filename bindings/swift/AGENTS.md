# Repository Guidelines

`Sources/StrawProtos/straw/v1/straw.pb.swift` is generated from the exact source recorded in `PROVENANCE.json`; never edit it by hand. Handwritten signing helpers live directly under `Sources/StrawProtos/`. Run `make check` before publishing. Protocol changes must first be released by `straw-protos`, then regenerated and released here with the same version tag.
