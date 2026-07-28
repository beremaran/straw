# Repository Guidelines

## Project Structure

`Sources/Straw/` contains the public Control REST client and models. `Tests/StrawTests/` contains standalone XCTest coverage. Keep the package independent of `straw-oss` and third-party runtime code. Egress work requires released, exactly pinned Swift protocol bindings.

## Build and Test

Run `make check` from the repository root. It runs the formatter lint, `swift test`, and a release build. Use Swift 5.9 or newer; CI validates both the macOS package and an unsigned generic iOS build.

## Style

Use standard Swift API naming, four-space indentation, immutable values where practical, and documentation comments for public declarations. Keep public models `Sendable` and preserve exact Straw JSON keys. Do not add dependencies for behavior available in Foundation.

## Tests

Test public behavior, wire serialization, error mapping, and receipt routes without external services. Every behavior change needs focused regression coverage. Keep tests deterministic and concurrency-safe.
