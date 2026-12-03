package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

// Mistake 1: Setting a header after w.Write().
// Result: The status/body headers are already committed on first Write, so X-After-Write is missing from response headers.
func brokenHeaderAfterWrite(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("first body"))
	w.Header().Set("X-After-Write", "ignored")
}

// Mistake 2: Calling w.WriteHeader twice.
// Result: First status (404) is sent; second WriteHeader (200) is ignored and logs "http: superfluous response.WriteHeader call".
func brokenDoubleWriteHeader(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("done"))
}

// Mistake 3: Missing return after writing an error response.
// Result: Execution continues and appends a second response payload into the same ResponseRecorder/connection.
func brokenMissingReturn(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_, _ = w.Write([]byte(`{"error":"bad request"}`))
	// Missing return here causes the handler to keep running:
	_, _ = w.Write([]byte(`{"status":"unexpected second write"}`))
}

// Fixed version: Header -> WriteHeader -> Write -> immediate return.
func fixedResponse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-After-Write", "included")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func runCase(name string, h http.HandlerFunc) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	h(rec, req)
	fmt.Printf("=== %s ===\nStatus: %d | X-After-Write: %q | Body: %s\n",
		name, rec.Code, rec.Header().Get("X-After-Write"), rec.Body.String())
}

func main() {
	runCase("Broken 1: Header after Write", brokenHeaderAfterWrite)
	runCase("Broken 2: Double WriteHeader", brokenDoubleWriteHeader)
	runCase("Broken 3: Missing return after error", brokenMissingReturn)
	runCase("Fixed: Proper order and return", fixedResponse)
}
