# straw-impersonator

A high-performance Go port of Python's popular [curl_cffi](https://github.com/lexiforest/curl_cffi) library. It wraps `libcurl-impersonate` using `cgo` to perform HTTP/1.1 and HTTP/2 requests with exact browser TLS, JA3/JA4, and HTTP/2 fingerprints. 

This allows your Go applications to successfully bypass advanced anti-bot protection mechanisms (such as Cloudflare, Akamai, etc.) by matching real browser fingerprints (Chrome, Safari, Firefox).

## Features

- **Browser Impersonation**: Mimics Chrome, Safari, Firefox, and other browser HTTP/2 and TLS signatures via `libcurl-impersonate`.
- **Idiomatic Go Interface**: Fully supports the standard `http.RoundTripper` interface, enabling integration with any Go library or package that uses `http.Client`.
- **High-Level requests-like API**: Provides clean helper methods (`Get`, `Post`, `NewClient`, `Session`) similar to Python's `requests` / `curl_cffi`.
- **Stateful Session / Cookie Jar**: Handles cookie persistence automatically using Go's built-in, thread-safe `net/http/cookiejar`.
- **Zero-Dependency Static Link**: Statically links `libcurl-impersonate` (including BoringSSL, nghttp2, brotli, etc.) producing a clean, single-binary build.

## Prerequisites

Before building your application, you must download the precompiled static `libcurl-impersonate` binary matching your system.

A helper script is provided in the repository to automate this:

```bash
./download.sh
```

This will automatically detect your OS (Linux with glibc/musl or macOS) and architecture (x86_64, arm64) and download the libraries into the `./deps` directory.

## Usage

### 1. One-off Impersonated Requests
Perform quick requests with a target browser signature using package-level helpers:

```go
package main

import (
	"fmt"
	"straw-impersonator"
)

func main() {
	resp, err := straw_impersonator.Get(
		"https://tls.peet.ws/api/all", 
		straw_impersonator.WithImpersonate("chrome120"),
	)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Status Code: %d\n", resp.StatusCode)
	fmt.Println(resp.Text())
}
```

### 2. Stateful Client (Session)
Persist cookies and session settings across multiple requests automatically:

```go
package main

import (
	"fmt"
	"time"
	"straw-impersonator"
)

func main() {
	client := straw_impersonator.NewClient(
		straw_impersonator.WithImpersonate("chrome120"),
		straw_impersonator.WithTimeout(10 * time.Second),
	)

	// Requests automatically persist and send cookies
	_, _ = client.Get("http://example.com/set-cookie")
	resp, _ := client.Get("http://example.com/get-cookies")
	
	fmt.Println(resp.Text())
}
```

### 3. Integrating with `http.Client`
You can plug the `Transport` directly into the standard library's `http.Client`:

```go
package main

import (
	"fmt"
	"net/http"
	"straw-impersonator"
)

func main() {
	// Create the impersonating RoundTripper
	transport := straw_impersonator.NewTransport("safari15_5")
	
	client := &http.Client{
		Transport: transport,
	}

	req, _ := http.NewRequest("GET", "https://tls.peet.ws/api/all", nil)
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Printf("Status: %s\n", resp.Status)
}
```

## Supported Targets

The `impersonate` options correspond to those supported by `libcurl-impersonate`. E.g.:
- `chrome100`, `chrome104`, `chrome110`, `chrome116`, `chrome120`, `chrome`
- `safari15_3`, `safari15_5`, `safari16_0`, `safari`
- `firefox100`, `firefox117`, `firefox`
