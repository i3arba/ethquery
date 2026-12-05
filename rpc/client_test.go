package rpc

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeNode starts a pretend Ethereum node for one test.
// It answers every request with the same status and body.
// t is the test it belongs to, status is the HTTP code to send (like 200),
// and body is the text to send back (like a JSON-RPC reply).
// This func is very much alike the `vm.mockCall()` from Foundry.
func fakeNode(t *testing.T, status int, body string) *httptest.Server {
	// If something fails, point at the test line that called fakeNode,
	// not at a line inside this helper.
	t.Helper()

	// Start a real HTTP server on this computer, on a random free port.
	// It runs in the background until we close it.
	server := httptest.NewServer(
		// HandlerFunc turns our function into the type NewServer expects.
		// The function runs once for every request the server receives.
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// w is where we write the reply, r is the request that came in.
			// We don't need r here. Task 3.7 reads it.

			// Send the status code first. It must come before the body,
			// or Go sends 200 on its own.
			w.WriteHeader(status)

			// Then write the body into the reply.
			// Fprint is Print, but into w instead of the screen.
			fmt.Fprint(w, body)
		}),
	)

	// Shut the server down when the test ends, not when fakeNode returns.
	// server.Close has no () because we pass the function to run later,
	// we don't call it now.
	t.Cleanup(server.Close)

	// Give the server back, so the test can read server.URL.
	return server
}

func TestCall(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		want    string
		wantErr string
	}{
		{"result", 200, `{"jsonrpc":"2.0","id":1,"result":"0x1b4"}`, "0x1b4", ""},
		{"node error", 200, `{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"method not found"}}`, "", "method not found"},
		{"node error with 400", 400, `{"jsonrpc":"2.0","id":1,"error":{"code":-32600,"message":"Unsupported method"}}`, "", "Unsupported method"},
		{"null result", 200, `{"jsonrpc":"2.0","id":1,"result":null}`, "", "result is empty"},
		{"not json", 200, `<html>hello</html>`, "", "decoding"},
		{"http error", 500, `oops`, "", "500"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := fakeNode(t, tc.status, tc.body)
			got, err := NewClient(server.URL, time.Second).Call("eth_blockNumber")

			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("got error %v, want one containing %q", err, tc.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
