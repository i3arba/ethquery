package rpc

import (
	"fmt"
	"io"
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

// TestCallSendsRequest check if the request body matches the expected format/data
func TestCallSendsRequest(t *testing.T) {
	// Holds the request body the fake server receives, which is what Call sent.
	var got string
	// Creates a new test server
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Read the body of the request that came in from our Client.
		b, _ := io.ReadAll(r.Body)
		// Save the body as text in got, so the test can check it later.
		got = string(b)
		// Send back any valid reply, so Call doesn't fail.
		fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":"0x1"}`)
	}))
	// Close the server when this test ends.
	defer srv.Close()

	// Once it's ready, we create a new Client using the srv.URL and a one-second timeout
	c := NewClient(srv.URL, time.Second)

	// FIRST CALL
	// This runs the handler, which saves the request body in got.
	// So, we will compare the `got` received for this method
	// against the want we define below

	// Then, we check if the client work by calling a method and checking its return
	if _, err := c.Call("eth_blockNumber"); err != nil {
		// If not, bubble an error with the received error and stop here.
		t.Fatalf("unexpected error: %v", err)
	}
	// Otherwise, create the expected request body
	want := `{"jsonrpc":"2.0","id":1,"method":"eth_blockNumber","params":[]}`
	// Check against the received body
	if got != want {
		// If it's not equal, emit an error
		t.Errorf("sent %s\nwant %s", got, want)
	}

	// SECOND CALL
	// It will once again run the handler and save the request body in got
	// That new got will be compared to our new want declared below.
	// Each call generates a new got based on the inputs/methods & param received

	if _, err := c.Call("eth_getBalance", "0xabc", "latest"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Define the expected request
	want = `{"jsonrpc":"2.0","id":1,"method":"eth_getBalance","params":["0xabc","latest"]}`

	if got != want {
		t.Fatalf("sent %s\nwant %s", got, want)
	}
}

func TestCallTimeout(t *testing.T) {

	// Creates a new test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Add the delay for an answer to arrive
		time.Sleep(200 * time.Millisecond)

		// Send back any valid reply, so Call doesn't fail.
		fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":"0x1"}`)
	}))

	defer server.Close()

	client := NewClient(server.URL, 50*time.Millisecond)

	_, err := client.Call("eth_blockNumber")
	if err == nil {
		t.Fatal("expected a timeout error, got none")
	}
	t.Log(err)
}

func TestCallNodeDown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))

	url := server.URL

	server.Close()

	client := NewClient(url, time.Second)

	_, err := client.Call("eth_blockNumber")
	if err == nil {
		t.Fatalf("expected a connection refused error, got none")
	}
	t.Log(err)
}
