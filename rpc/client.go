package rpc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

////////////////////////////////////
//			   Types			  //
////////////////////////////////////

// This is a solidity-like struct.
// Although the syntax is very different
// All the structs are internal, thus lowercase
type request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	// This new "type" means: a value of any type.
	Params []any `json:"params"`
}

type response struct {
	Result string `json:"result"`
	// response has a inner struct type
	// As it has the * as prefix, it means a pointer to an rpcError.
	// It stays nil when the reply has no error.
	Error *rpcError `json:"error"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// The type Client talks to one Ethereum node.
type Client struct {
	url  string
	http *http.Client
}

////////////////////////////////////
//			   Funcs			  //
////////////////////////////////////

// NewClient returns a Client for the node at `url`
// that gives up after timeout
func NewClient(url string, timeout time.Duration) *Client {
	// &Client build a new Client and return its address, not a copy.
	return &Client{
		url: url,
		// GO has no built in timeout. So, if we don't add it
		// It could freeze the program
		http: &http.Client{Timeout: timeout},
	}
}

// By adding (c *Client) before the func name, it attaches the function to Client
// So, it allows us to use it as an "extension" of client. Like "use SafeERC20 for ERC20" in Solidity
// Call sends one JSON-RPC request and returns the result, which must be a string
func (c *Client) Call(method string, params ...any) (string, error) {
	// No params gives nil, which becomes null in JSON. The node wants [].
	if params == nil {
		params = []any{}
	}

	// Then, we create the request body by using the Marshal func & the request struct
	// At this point the ID is not relevant. So it is hardcoded as 1.
	body, err := json.Marshal(request{JSONRPC: "2.0", ID: 1, Method: method, Params: params})
	if err != nil {
		// We wrapped the bubbled up error and return it, preserving both contexts
		return "", fmt.Errorf("encoding %s request: %w", method, err)
	}

	// We Post into the clients http, using the
	// client url, the content type and a bytes body
	resp, err := c.http.Post(c.url, "application/json", bytes.NewReader(body))
	// If it returns an error, we bubble it up
	if err != nil {
		return "", fmt.Errorf("calling %s: %w", method, err)
	}

	// Close the reply when Call returns, on every path out.
	defer resp.Body.Close()

	// So far, we know that this particular call returned a string and not an error
	// However, this string can still be wrong, and that's what we will check now

	// We create a new local var name out
	// and its type is the `response` struct
	var out response
	// We decode the `resp.Body` into the &out pointer
	// So the variable above holds the decoded value
	decodeErr := json.NewDecoder(resp.Body).Decode(&out)
	// The decoding process could've lead to a new failure, so we need to check
	// if the decoding succeeded and the return has an error
	if decodeErr == nil && out.Error != nil {
		// We say that node's request received an error
		return "", fmt.Errorf("%s: node error %d: %s", method, out.Error.Code, out.Error.Message)
	}

	// So, then we check if the answer received from the node is ok.
	if resp.StatusCode != http.StatusOK {
		// If not, we return a error telling what's wrong
		return "", fmt.Errorf("calling %s: http status %s", method, resp.Status)
	}

	// But if the decoding process errored
	if decodeErr != nil {
		// We bubble the wrapped error with our message
		return "", fmt.Errorf("decoding %s response: %w", method, decodeErr)
	}

	// If there is no error, we check if the result is populated
	if out.Result == "" {
		// If not, we also need to return an error
		return "", fmt.Errorf("%s result is empty:", method)
	}

	return out.Result, nil
}
