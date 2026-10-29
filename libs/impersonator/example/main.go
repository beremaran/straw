package main

import (
	"fmt"
	"net/http"
	"straw-impersonator"
	"time"
)

func main() {
	// Start a local test server to verify stateful cookie persistence
	mux := http.NewServeMux()
	mux.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name:  "foo",
			Value: "bar",
			Path:  "/",
		})
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Cookie set successfully"))
	})
	mux.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("foo")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("No 'foo' cookie found!"))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fmt.Sprintf("Successfully retrieved cookie 'foo' with value: '%s'", cookie.Value)))
	})

	server := &http.Server{
		Addr:    "127.0.0.1:18080",
		Handler: mux,
	}
	go func() {
		_ = server.ListenAndServe()
	}()
	defer server.Close()
	time.Sleep(100 * time.Millisecond) // Give the server a moment to bind

	// 1. One-off request impersonating Safari 15.5
	fmt.Println("--- Test 1: One-off Impersonated GET Request ---")
	resp, err := straw_impersonator.Get(
		"https://tls.peet.ws/api/all",
		straw_impersonator.WithImpersonate("safari15_5"),
		straw_impersonator.WithSkipVerify(),
	)
	if err != nil {
		fmt.Printf("Request failed: %v\n", err)
		return
	}

	fmt.Printf("Status: %d\n", resp.StatusCode)
	text := resp.Text()
	fmt.Printf("Body length: %d bytes\n", len(text))
	if len(text) > 400 {
		fmt.Println("Response sample:")
		fmt.Println(text[:400])
	} else {
		fmt.Println(text)
	}

	// 2. Stateful client (Session) testing Cookies on local server
	fmt.Println("\n--- Test 2: Stateful client cookie jar persistence (Local Server) ---")
	client := straw_impersonator.NewClient(
		straw_impersonator.WithImpersonate("chrome120"),
		straw_impersonator.WithTimeout(5*time.Second),
		straw_impersonator.WithSkipVerify(),
	)

	// Set cookie
	fmt.Println("Requesting /set to receive cookie...")
	resp, err = client.Get("http://127.0.0.1:18080/set")
	if err != nil {
		fmt.Printf("Failed to set cookie: %v\n", err)
		return
	}
	fmt.Printf("Response: %s (Status: %d)\n", resp.Text(), resp.StatusCode)

	// Fetch cookie
	fmt.Println("Requesting /get to send cookie back...")
	resp, err = client.Get("http://127.0.0.1:18080/get")
	if err != nil {
		fmt.Printf("Failed to fetch cookie: %v\n", err)
		return
	}
	fmt.Printf("Response: %s (Status: %d)\n", resp.Text(), resp.StatusCode)
}
