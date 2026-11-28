# Go SDK

The REST API has a small Go client. It accepts a base URL and an optional deployment token. For the Python client,
see [Python SDK](sdk-python.md).

## Install

```sh
GOPRIVATE=git.kwilabs.net go get git.kwilabs.net/straw/straw-monorepo/sdks/go@v0.5.0
```

## Send a request

```go
package main

import (
    "context"
    "errors"
    "fmt"
    "log"
    "os"
    "time"

    straw "git.kwilabs.net/straw/straw-monorepo/sdks/go"
)

func main() {
    client := straw.NewClient("http://localhost:8080", os.Getenv("STRAW_AUTH_TOKEN"))
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    response, err := client.Do(ctx, straw.Request{
        Method: "GET",
        URL:    "https://example.com",
        Routing: &straw.RoutingHints{Country: "AU", Tags: []string{"residential"}, StickySessionID: "checkout-42"},
        Headers: []straw.Header{{Name: "X-Request-Source", ValueBase64: "YXBw"}},
    })
    if err != nil {
        var apiErr *straw.APIError
        if errors.As(err, &apiErr) {
            log.Printf("Straw error code=%s retryable=%t request_id=%s", apiErr.Response.Code, apiErr.Response.Retryable, apiErr.Response.RequestID)
            return
        }
        log.Fatal(err)
    }
    fmt.Println(response.Status, response.RequestID)
}
```

The `v0.5.0` tag of the `git.kwilabs.net/straw/straw-monorepo/sdks/go` module supports the fields shown above plus
`Body`, `FingerprintProfile`, `TimeoutMs`, `Replayable`, and `ResponseBodyMode`. The pre-`v0.5.0` legacy module paths
are historical; the [repository README](../../../README.md) install note covers them. Header values are base64-encoded
bytes. Non-2xx Straw responses are returned as `*straw.APIError` with `HTTPStatus` and the parsed error envelope.

The Go package exports `BodyMode`, `ReceiptDirection`, and `ReceiptState` string-backed types for request and response
bodies and receipts. Their JSON values are unchanged, and the client rejects unknown values when it decodes responses.

`Request.Routing` carries optional tags, country, region, IP type, and sticky-session ID constraints. GET, HEAD, and
OPTIONS requests become replayable by default. Set `Replayable: straw.BoolPtr(false)` to disable that default, or
`Replayable: straw.BoolPtr(true)` when another method is safe to retry. Nil uses the method default.

Create one client per base URL/token and reuse it; the client is safe for concurrent requests through Go's shared
HTTP transport. Every call accepts a context, so set a deadline and cancel abandoned work. The SDK does not retry:
inspect `APIError.Response.Retryable`, `RetryAfterMs`, and application idempotency before replay. Response bodies are
fully represented by the bounded API envelope or receipt and require no caller-owned HTTP body close. Proxy failures
preserve an optional `APIError.Response.UpstreamStatus` pointer, including `407`, without exposing credentials. Use structured
request IDs/error codes in logs and never log tokens, headers, URLs, bodies, or signed receipt references.

For a large body, use `CreateReceipt`, one or more `UploadReceiptPart` calls, and `CompleteReceipt`; then set
`RequestBody{Mode: "receipt", ReceiptID: receipt.ReceiptID}`. Set `ResponseBodyMode: "receipt"` to store a response,
and open it with `DownloadReceipt`.

This is a one-part request receipt; larger uploads use the same calls with positive part numbers and completion still
requires the complete `1..N` set:

```go
body := []byte("request body")
sum := sha256.Sum256(body)
receipt, err := client.CreateReceipt(ctx, straw.CreateReceiptInput{
    Direction: "request", SizeBytes: int64(len(body)), SHA256Hex: hex.EncodeToString(sum[:]),
})
if err != nil { log.Fatal(err) }
if _, err = client.UploadReceiptPart(ctx, receipt.ReceiptID, 1, bytes.NewReader(body), int64(len(body)), hex.EncodeToString(sum[:])); err != nil {
    log.Fatal(err)
}
if _, err = client.CompleteReceipt(ctx, receipt.ReceiptID); err != nil { log.Fatal(err) }
response, err := client.Do(ctx, straw.Request{
    Method: "POST", URL: "https://example.com/upload", Replayable: straw.BoolPtr(false),
    Body: &straw.RequestBody{Mode: "receipt", ReceiptID: receipt.ReceiptID},
})
if err != nil { log.Fatal(err) }
fmt.Println(response.Status, response.RequestID)
```

Add `bytes`, `crypto/sha256`, and `encoding/hex` to the imports in this receipt example. For a response receipt,
set `ResponseBodyMode: "receipt"`, read `response.Body.ReceiptID`, and close the `io.ReadCloser` returned by
`DownloadReceipt` after copying it.

The REST client is the supported application SDK surface. The Go worker SDK follows the negotiated protocol
compatibility matrix and may change between pre-1.0 minors. Generated package documentation and source are linked from
the public tagged repositories; use only versions listed in [Compatibility and versioning](../../../COMPATIBILITY.md).

This client defaults `GET`, `HEAD`, and `OPTIONS` to replayable; other methods remain non-replayable unless the
tagged client request type permits an explicit override. It does not automatically retry a failed request.
