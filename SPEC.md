# ethquery build spec

This spec answers one question: what do I build for project 2, in what order, and how do I know each piece works? It covers a small JSON-RPC client written with only Go's standard library, three read-only questions to an Ethereum node (latest block, balance, gas price), the command-line entry point, and tests that never touch the network. Sending transactions, calling contracts, `big.Int` arithmetic and go-ethereum are out of scope. Project 3 brings go-ethereum and real `big.Int` math, and project 4 reads contracts.

## Project layout

The layout keeps all the network code in one package that knows nothing about the command line.

```
ethquery/
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── main.go
└── rpc/
    ├── hex.go
    ├── hex_test.go
    ├── client.go
    ├── client_test.go
    ├── eth.go
    └── eth_test.go
```

The `rpc` package is one package split across three files, which Go treats as one unit, so a function in `eth.go` can use a private helper in `client.go` without importing anything. It uses only the standard library. `main.go` is where your ethkit packages come in, to check the address and convert units, so `rpc` always returns raw wei and leaves the formatting to the caller. The tradeoff is that the address check and the conversion live in `main.go`, which you check by hand in task 5.5 rather than with `go test`.

## Step 1: start the module and find a node

This step creates the module, gets you a node to talk to, and has you send your first request by hand, before you write any Go.

### 1.1 Start the module

This task creates the module, the same way as in ethkit.

Run `go mod init github.com/i3arba/ethquery` in the repo root, add a `main.go` with `package main` and an empty `func main() {}`, and run `go build`. Done when it produces an `ethquery` binary that does nothing.

### 1.2 Get a node URL

This task gives you the address of an Ethereum node, which every later run needs.

A node is a computer running Ethereum software that keeps a copy of the chain and answers questions about it. You reach one through a URL, called an RPC endpoint. Get a mainnet URL from any provider (Alchemy and Infura give free ones after sign-up, and some public endpoints need no account at all). A provider URL usually carries your API key, so it is a secret and never goes in a `.go` file or anywhere else git tracks. The program reads it from an environment variable instead, a named value your terminal hands to every program it starts, and the variable is `ETH_RPC_URL`, the same name Foundry's `cast` reads.

The repo holds two files for this, with the same convention as a Foundry project. `.env.example` is committed and lists every variable the project needs, with a placeholder value, so anyone who clones the repo knows what to fill in. `.env` holds your real value, and `.gitignore` lists it, so git never sees it. Create yours from the example and put your URL in it.

```bash
cp .env.example .env
```

Run `git status` and check that `.env` does not appear (while `.env.example` does), and `git check-ignore .env`, which prints `.env` when the ignore rule works. Then load the file into your terminal.

```bash
set -a && source .env && set +a
echo $ETH_RPC_URL
```

`source .env` runs each line of the file in your current terminal, which sets the variable. On its own, though, a variable set this way stays inside the terminal and is not handed to programs like `curl` or `ethquery`. `set -a` switches on "hand every variable I set to programs", and `set +a` switches it back off.

The loaded variable lasts for the current terminal window only, so run the `source` line again in each new window. That is the tradeoff of this setup. Foundry reads `.env` by itself, while ethquery does not, since reading the file in Go means writing a small parser, which is out of scope here. The setting is also invisible, since nothing tracked in the repo shows it, so the program has to say clearly when it is missing (task 5.2).

### 1.3 Talk to the node by hand

This task shows you the exact messages your Go code will send and receive.

Nodes speak JSON-RPC: you POST a small JSON object naming a method, and the node replies with another JSON object. Send one with `curl`.

```bash
curl -s -X POST -H "Content-Type: application/json" \
  --data '{"jsonrpc":"2.0","id":1,"method":"eth_blockNumber","params":[]}' \
  "$ETH_RPC_URL"
```

The reply looks like this, with a different number.

```json
{"jsonrpc":"2.0","id":1,"result":"0x1950eaf"}
```

The request has four fields. `jsonrpc` is always `"2.0"`, `id` is any number the node copies into its reply so you can match them up, `method` is the question, and `params` is a list of arguments, empty here. The reply carries either a `result` or an `error`, never both. Now ask for a method that does not exist by changing `eth_blockNumber` to `eth_foo` and sending it again.

```json
{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"Method not found"}}
```

Providers disagree on the HTTP status that comes with this reply. Some public nodes send 200 (success) even though the call failed, while Alchemy sends 400 (bad request). Add `-w '\nHTTP %{http_code}\n'` to the `curl` command to see which one yours sends. Either way, the useful part is the `error` field in the body, so step 3 reads the body before it trusts or blames the HTTP status.

The result `0x1950eaf` is a hex quantity, a number written in base 16 with a `0x` in front. Turn it into a normal number with `printf '%d\n' 0x1950eaf` (your block will differ). Step 2 teaches Go to do that.

## Step 2: hex quantities

This step builds `ParseQuantity` in seven small tasks, which turns a hex quantity like `"0x1b4"` into a decimal string like `"436"`.

Every number a node returns comes back this way, so this function sits under everything else in the project. It returns a decimal string, not a Go number, because balances do not fit in Go's normal integers. A `uint64` tops out at 18,446,744,073,709,551,615 wei, which is about 18.4 ether, so an ordinary wallet would overflow it. Your ethkit `Convert` already takes decimal strings, so the two fit together.

### 2.1 Create the package

This task creates the folder and first file of the `rpc` package.

Create a folder `rpc` and a file `rpc/hex.go` inside it, starting with `package rpc`.

### 2.2 Write the function shell

This task adds a function that compiles but does nothing yet.

```go
// ParseQuantity turns a hex quantity such as "0x1b4" into a decimal string such as "436".
func ParseQuantity(s string) (string, error) {
	return "", nil
}
```

Run `go build ./...` and expect no output.

### 2.3 Reject bad input

This task fills in the input checks, in the same style as the address checks in ethkit.

A valid quantity starts with `0x` and is followed by at least one hex character (`0` to `9`, `a` to `f`, or `A` to `F`). Check the prefix with `strings.HasPrefix(s, "0x")`, take `body := s[2:]`, and check the body with a helper you write below `ParseQuantity`.

```go
func isHex(s string) bool
```

It works like `isDigits` in ethkit, returning `false` for an empty string and for any byte outside the allowed ranges, except that a byte now has three ranges to fall in. A condition like `c >= '0' && c <= '9' || c >= 'a' && c <= 'f'` works because `&&` binds tighter than `||`, the same as in Solidity, so it reads as "(digit) or (lowercase letter)". Add the third range for capitals.

When a check fails, return `"", fmt.Errorf("invalid quantity: %q", s)`. When both pass, return `body, nil` for now.

### 2.4 Test bad input

This task writes the error test, with a plain list as the table, since each row is only one string.

Create `rpc/hex_test.go` with `package rpc` and this test.

```go
func TestParseQuantityErrors(t *testing.T) {
	cases := []string{"", "1b4", "0x", "0xzz", "0x-1", "0X1b4"}
	for _, s := range cases {
		t.Run(s, func(t *testing.T) {
			_, err := ParseQuantity(s)
			if err == nil {
				t.Errorf("ParseQuantity(%q) returned no error", s)
			}
		})
	}
}
```

| Input | Why it fails |
|---|---|
| `""` | no prefix |
| `"1b4"` | no prefix |
| `"0x"` | empty body |
| `"0xzz"` | `z` is not hex |
| `"0x-1"` | `-` is not hex |
| `"0X1b4"` | the prefix must be a lowercase `x` |

Run `go test -v ./rpc`. The `-v` flag prints every row, and you will see the empty-string row named `#00`, because Go cannot name a subtest with an empty string.

### 2.5 Parse the number

This task replaces the temporary `return body, nil` with the real conversion.

```go
n, ok := new(big.Int).SetString(body, 16)
if !ok {
	return "", fmt.Errorf("invalid quantity: %q", s)
}
return n.String(), nil
```

Add `"math/big"` to the imports. `big.Int` is Go's number with no size limit, the closest thing to Solidity's `uint256` (and beyond it). `new(big.Int)` creates one set to zero, `SetString(body, 16)` reads `body` as base 16 into it, and `ok` is `false` when that fails. `n.String()` writes it back out in base 10. This is all the `big.Int` you need in this project, and adding or comparing these numbers waits for project 3.

`SetString` already rejects most bad input, so you might wonder why `isHex` stays. Try it: temporarily delete the `isHex` check, run the tests, and watch `0x-1` pass, because `SetString` happily reads a minus sign and returns -1. A quantity is never negative, so put the check back.

### 2.6 Test the conversions

This task checks real conversions you can verify with `printf '%d\n'`.

Add `TestParseQuantity` with a struct table of two fields, `hex, want string`, and the usual `got`/`want` body with `t.Fatalf` on an unexpected error.

| hex | want |
|---|---|
| `0x0` | `0` |
| `0x1` | `1` |
| `0x1b4` | `436` |
| `0x1B4` | `436` |
| `0x3b9aca00` | `1000000000` |
| `0xde0b6b3a7640000` | `1000000000000000000` |
| `0xffffffffffffffff` | `18446744073709551615` |
| `0x10000000000000000` | `18446744073709551616` |

`0x3b9aca00` is 1 gwei in wei and `0xde0b6b3a7640000` is 1 ether in wei, which you will see again in step 4. The last two rows are the largest `uint64` and one more than that. If you had used `strconv.ParseUint` instead of `big.Int`, the final row would fail with an overflow error, and that row is why this project uses `big.Int` at all.

### 2.7 Fuzz it

This task adds a fuzz test, and it first works out the property the test checks, because the code only makes sense once you know what must hold and why.

#### What a property is

This part explains what a fuzz test checks, which is different from what a table test checks.

A property is a statement about your function that is true for every input, not just for the inputs you picked. Task 2.6 checks eight answers you chose by hand, while a fuzz test checks one statement against thousands of inputs the fuzzer picks for you. It is the same idea as a Foundry invariant such as "total supply equals the sum of all balances", which must hold no matter what sequence of calls came before.

You find a property by asking "what do I know about the right answer without working it out myself?" Most properties come in one of three shapes.

| Shape | What it says | Example |
|---|---|---|
| Round trip | doing something and then undoing it gives back what you started with | ethkit: converting ether to wei and back gives the same amount |
| Second opinion | another way of getting the answer, one you already trust, must agree with yours | this task |
| Never changes | some part of the input comes out of the function untouched | ethkit: lowercasing a checksummed address gives back the lowercase input |

#### The property in this task

This part states the property for `ParseQuantity` and argues why it has to be true.

The property is this: for every `uint64` number `n`, `ParseQuantity` of `n` written in hex returns `n` written in decimal, with no error.

It holds because hex and decimal are two ways of writing the same number, the way "twelve" and "12" are. `ParseQuantity` only changes how the number is written, never its value, so whatever number goes in must come out. That is just the definition of the function, stated for all inputs at once, and most good properties are exactly that.

To check it, you need the right answer for a random `n` without using your own code, and that is where the second opinion comes in. Go's standard library already writes numbers both ways: `fmt.Sprintf("0x%x", n)` gives hex, and `strconv.FormatUint(n, 10)` gives decimal. Many programs rely on both, so when your result disagrees with them, the bug is almost certainly yours. The tradeoff is that the test can only reach inputs the second opinion can produce, which leads to its blind spots below.

The property catches mistakes that break ordinary numbers. Reading the body in base 10 instead of 16 fails it, and so does slicing off one character too many or too few with the `0x`.

It misses three things, and each one is covered by another test.

| Blind spot | Why the fuzzer never reaches it | Covered by |
|---|---|---|
| capital letters | `%x` writes lowercase only | the `0x1B4` row in task 2.6 |
| numbers above `uint64` | the fuzzer only generates `uint64` | the last row in task 2.6 |
| bad input | every generated string is valid hex | task 2.4 |

So the three tests split the work. Task 2.4 checks bad input, task 2.6 checks edge cases you chose, and this task checks ordinary input in bulk.

#### Write it

This part turns the property into code.

```go
func FuzzParseQuantity(f *testing.F) {
	f.Add(uint64(436))
	f.Fuzz(func(t *testing.T, n uint64) {
		hex := fmt.Sprintf("0x%x", n)
		// your checks go here
	})
}
```

`f.Add` gives the fuzzer a starting number, and Go then varies it. For 436, `hex` is `"0x1b4"`. Get the second opinion with `want := strconv.FormatUint(n, 10)`, then call `ParseQuantity(hex)` and write the property as two checks: the error is `nil`, and the result equals `want`. Add `"fmt"` and `"strconv"` to the test imports.

Run it with `go test -fuzz=FuzzParseQuantity -fuzztime=30s ./rpc`. To see the property do its job, change the `16` in `SetString` to `10`, fuzz again, and watch it fail straight away on the starting number, because `1b4` is not a valid number in base 10. Put the `16` back.

Done when `go test ./rpc` passes and 30 seconds of fuzzing finds nothing.

## Step 3: the JSON-RPC client

This step builds `Call` in eight small tasks, the one function that sends any request to the node and returns its result.

`Call` works in four parts (build the request, send it, read the reply, check it for errors), and tasks 3.3, 3.4 and 3.5 build them. Until task 3.6 you check each part with a temporary line in `main.go`, and from then on you check them with a fake node that runs inside the test.

### 3.1 Describe the messages

This task writes Go types that match the JSON you saw in task 1.3.

Create `rpc/client.go` with `package rpc` and three structs.

```go
type request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type response struct {
	Result string    `json:"result"`
	Error  *rpcError `json:"error"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
```

The text in backticks after each field is a tag, a label that the `encoding/json` package reads to know which JSON key goes with which field. The struct names are lowercase because nothing outside the package needs them, but the field names must be capitalised. `encoding/json` lives in another package, so it can only see exported fields, and a lowercase field would be silently skipped, with no error at all.

Two field types are new. `any` means "a value of any type", which `Params` needs because one method takes an address and a word like `"latest"`, while another takes nothing. `*rpcError` is a pointer, a reference to an `rpcError` that can also be `nil`, meaning "nothing there". When the reply has no `error` key, `Error` stays `nil`, and that is how `Call` will tell success from failure.

`Result` is a plain `string`, because all three methods in this project return a hex quantity, and a string is the easiest type to work with. The tradeoff is that methods returning an object, such as `eth_getBlockByNumber`, would fail to decode. Project 3 handles those with go-ethereum.

### 3.2 The Client type

This task creates the value that remembers which node to talk to.

```go
// Client talks to one Ethereum node.
type Client struct {
	url  string
	http *http.Client
}

// NewClient returns a Client for the node at url that gives up after timeout.
func NewClient(url string, timeout time.Duration) *Client {
	return &Client{
		url:  url,
		http: &http.Client{Timeout: timeout},
	}
}
```

Add `"net/http"` and `"time"` to the imports. `&Client{...}` builds a `Client` and returns a pointer to it, so every method you add later works on the same value instead of a copy. The fields are lowercase, so code outside the package cannot change the URL after the client is created.

The timeout is there because Go's default HTTP client waits forever, and a stuck node would freeze your program. `time.Duration` is a length of time, written like `10 * time.Second`. Taking it as a parameter instead of fixing it at 10 seconds is what lets a test in task 3.8 use 50 milliseconds and finish quickly. The tradeoff is one more argument at every call site.

### 3.3 Build the request

This task starts `Call`, the first method in the project, and has it build the JSON body.

```go
// Call sends one JSON-RPC request and returns the result, which must be a string.
func (c *Client) Call(method string, params ...any) (string, error) {
	// build the request here
}
```

`(c *Client)` before the name attaches the function to `Client`, so you call it as `client.Call(...)`, and inside it `c` is that client, much like calling a function on a contract instance. `params ...any` accepts any number of arguments, so `Call("eth_blockNumber")` and `Call("eth_getBalance", addr, "latest")` both work, and inside the function `params` is a slice.

Inside `Call`, write these three steps.

1. When no params were passed, `params` is `nil`, and `encoding/json` writes a `nil` slice as `null`. JSON-RPC wants an empty list, so set `params = []any{}` when `params == nil`.
2. Build the JSON with `body, err := json.Marshal(request{JSONRPC: "2.0", ID: 1, Method: method, Params: params})`. It returns bytes, and an error only for values JSON cannot represent. When `err` is not `nil`, return `"", fmt.Errorf("encoding %s request: %w", method, err)`. `%w` wraps the original error inside yours, so the message keeps both your context and Go's own reason.
3. For now, return `string(body), nil`.

The `id` is always 1, because ethquery sends one request at a time and waits for its answer, so there is nothing to match up. The tradeoff is that sending several requests at once, which project 5 does, needs real ids.

To see it work, put a temporary line in `main`, with `"fmt"`, `"time"` and `"github.com/i3arba/ethquery/rpc"` imported.

```go
fmt.Println(rpc.NewClient("", time.Second).Call("eth_blockNumber"))
```

`fmt.Println` accepts both values `Call` returns, so `go run .` prints the body followed by `<nil>`, the empty error. Check that it ends in `"params":[]`. Then comment out the `if params == nil { ... }` check from step 1, run again, and see `"params":null`, which is why that check exists. Put it back.

### 3.4 Send it

This task replaces the temporary return with a real HTTP request.

```go
resp, err := c.http.Post(c.url, "application/json", bytes.NewReader(body))
if err != nil {
	return "", fmt.Errorf("calling %s: %w", method, err)
}
defer resp.Body.Close()
```

`Post` needs the body as something it can read from, and `bytes.NewReader` wraps the bytes into one. Thanks to `%w`, a failed connection shows Go's reason after yours, such as "connection refused". `defer` schedules `resp.Body.Close()` to run when `Call` returns, whichever `return` it leaves through, which saves you from closing the reply on every path. It works a bit like the code after `_;` in a modifier.

For now, end with `return resp.Status, nil`, so you can see the status the node sent. Checking it waits for task 3.5, because the right check depends on what the body says.

Change the temporary line in `main` so the client uses your node, keeping the `.Call(...)` at the end, and add `"os"` to the imports.

```go
fmt.Println(rpc.NewClient(os.Getenv("ETH_RPC_URL"), 10*time.Second).Call("eth_blockNumber"))
```

Run `go run .` and expect `200 OK <nil>`.

### 3.5 Read the reply

This task decodes the JSON and then decides, from the body and the HTTP status together, whether the call worked.

```go
var out response
decodeErr := json.NewDecoder(resp.Body).Decode(&out)
```

`var out response` creates an empty `response`, and `&out` passes a pointer to it, so `Decode` can fill it in place. Keys in the JSON that have no matching field, like `jsonrpc` and `id`, are skipped. The error gets its own name, `decodeErr`, instead of reusing `err`, because you don't return it straight away. A failed decode only matters once you know the status was 200, so you keep it for later.

Then check, in this order, and return at the first one that matches.

1. `decodeErr == nil && out.Error != nil` means the body was valid JSON-RPC and the node reported an error. Return `fmt.Errorf("%s: node error %d: %s", method, out.Error.Code, out.Error.Message)`. This comes first because some providers send their error with a 400 status, and the node's message ("Unsupported method", "Must be authenticated") explains more than "400 Bad Request" does.
2. `resp.StatusCode != http.StatusOK` means the request failed with no JSON-RPC error to explain it, for example a 500 page from a broken server. Return `fmt.Errorf("calling %s: http status %s", method, resp.Status)`. Remove the status check you wrote in task 3.4 if you had one there, since this replaces it.
3. `decodeErr != nil` means the status was 200 but the body was not JSON. Return `fmt.Errorf("decoding %s response: %w", method, decodeErr)`.
4. `out.Result == ""` means there was neither an error nor a result, for example `"result": null`. Return `fmt.Errorf("%s: empty result", method)`.
5. Otherwise return `out.Result, nil`.

The order is the design. Reading the body first means you get the node's own explanation whenever it sends one, whatever the status. The tradeoff is that `Call` now reads the body even on failed requests, and the checks only make sense in this exact order, so moving one line breaks the logic quietly. The tests in task 3.6 have a row for each check, so they catch that.

Run `go run .` and expect a hex block number followed by `<nil>`. Change the method in the temporary line to `eth_foo`, run again, and expect your node-error message, matching what `curl` showed in task 1.3. The code depends on the provider (-32601 on a public node, -32600 on Alchemy), and the empty result prints as nothing in front of it. Then delete the temporary line, since tests take over from here.

### 3.6 A fake node for tests

This task builds a test helper that answers like a node without touching the network, so tests run offline and can fake any reply.

`net/http/httptest` starts a real HTTP server inside your test, on a random local port, and you decide what it answers. It plays the role `vm.mockCall` plays in Foundry: you set the answer, then check how your code reacts. Create `rpc/client_test.go` with this helper.

```go
// fakeNode starts a test server that answers every request with status and body.
func fakeNode(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}
```

The function inside `http.HandlerFunc(...)` runs once per request. `r` is the request that came in, and `w` is where you write the reply, first the status, then the body (`fmt.Fprint` writes to it like `Println` writes to the screen). `srv.URL` is the address to point your client at. `t.Cleanup(srv.Close)` shuts the server down when the test ends, and `t.Helper()` makes a failure point at the test line instead of inside the helper.

Test files need their imports too (`fmt`, `net/http`, `net/http/httptest` and more as you go), and VS Code adds them on save. Now write `TestCall` with a table of five fields.

```go
cases := []struct {
	name    string
	status  int
	body    string
	want    string
	wantErr string
}{
	{"result", 200, `{"jsonrpc":"2.0","id":1,"result":"0x1b4"}`, "0x1b4", ""},
	// add the other rows from the table below
}
```

| name | status | body | want | wantErr |
|---|---|---|---|---|
| result | 200 | `{"jsonrpc":"2.0","id":1,"result":"0x1b4"}` | `0x1b4` | |
| node error | 200 | `{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"method not found"}}` | | `method not found` |
| node error with 400 | 400 | `{"jsonrpc":"2.0","id":1,"error":{"code":-32600,"message":"Unsupported method"}}` | | `Unsupported method` |
| null result | 200 | `{"jsonrpc":"2.0","id":1,"result":null}` | | `empty result` |
| not json | 200 | `<html>hello</html>` | | `decoding` |
| http error | 500 | `oops` | | `500` |

Backtick strings are raw strings, so the double quotes inside the JSON need no escaping. `wantErr` is a piece of text the error must contain, and an empty `wantErr` means the row expects success. In each row, start a fake node with `fakeNode(t, tc.status, tc.body)` and call `NewClient(srv.URL, time.Second).Call("eth_blockNumber")`. Then branch on `wantErr`.

```go
if tc.wantErr != "" {
	if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
		t.Fatalf("got error %v, want one containing %q", err, tc.wantErr)
	}
	return
}
```

`err.Error()` turns the error into its message text. The `return` ends the row, so the code after this block only runs for rows that expect success. Those rows get the same two checks as `TestParseQuantity`: fail with `t.Fatalf` when `err != nil`, since a success row should have no error at all, then fail with `t.Errorf` when `got != tc.want`. Run `go test -v ./rpc`.

### 3.7 Check what you send

This task tests the other direction, that the request body is exactly what a node expects.

This fake node keeps a copy of the body it received in a variable declared outside the handler. A function written inside another function can read and change the outer function's variables, which is how the handler hands the body back to the test.

```go
func TestCallSendsRequest(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":"0x1"}`)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, time.Second)
	if _, err := c.Call("eth_blockNumber"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := `{"jsonrpc":"2.0","id":1,"method":"eth_blockNumber","params":[]}`
	if got != want {
		t.Errorf("sent %s\nwant %s", got, want)
	}
}
```

Comparing the whole body as one string works because `encoding/json` always writes struct fields in the order you declared them. Add a second call at the end, `c.Call("eth_getBalance", "0xabc", "latest")`, and check that `got` is `{"jsonrpc":"2.0","id":1,"method":"eth_getBalance","params":["0xabc","latest"]}`.

Then prove the test can fail. In `rpc/client.go`, inside the `Call` method, change `params = []any{}` to `params = nil`, run `go test ./rpc`, and see the first check fail with `"params":null`. Put it back.

### 3.8 Timeouts and a node that is down

This task covers the two failures a fake node with a fixed answer cannot produce, a node that is too slow and a node that is not there.

For the slow node, write `TestCallTimeout` with a handler that waits before answering, `time.Sleep(200 * time.Millisecond)` followed by a valid result. Create the client with a 50 millisecond timeout and check that `Call` returns an error. Add `t.Log(err)` and run with `-v` to read Go's message, which mentions `Client.Timeout exceeded`.

For the missing node, write `TestCallNodeDown`. Start a server with an empty handler, save `srv.URL` in a variable, call `srv.Close()` right away, then point a client at the saved URL. Nothing is listening there any more, so `Call` must return an error, and `t.Log(err)` shows `connection refused`.

The timeout test takes 0.2 seconds, which is acceptable. The tradeoff of short timeouts in tests is that a busy machine could make one flaky, and 50 against 200 milliseconds leaves a wide enough gap.

Done when `go test ./rpc` passes with your Wi-Fi turned off, which proves none of these tests need the internet.

## Step 4: Ethereum methods

This step adds the three questions ethquery asks, each one a thin wrapper around `Call` and `ParseQuantity`.

### 4.1 Write the shared helper

This task writes the two lines every method needs once, so the methods themselves stay one line long.

Create `rpc/eth.go` with `package rpc` and a private helper.

```go
func (c *Client) quantity(method string, params ...any) (string, error)
```

It calls `c.Call(method, params...)`, returns the error if there is one, and otherwise returns `ParseQuantity` of the result. The `...` after `params` passes the slice along as separate arguments, the reverse of how `...any` collected them.

### 4.2 Write the three methods

This task adds the exported methods `main.go` will call.

| Method | Calls | With params |
|---|---|---|
| `func (c *Client) BlockNumber() (string, error)` | `eth_blockNumber` | none |
| `func (c *Client) Balance(addr string) (string, error)` | `eth_getBalance` | `addr`, `"latest"` |
| `func (c *Client) GasPrice() (string, error)` | `eth_gasPrice` | none |

Each one starts with `(c *Client)`, like `quantity`, because it needs the client to know which node to ask, and without it `c` does not exist inside the function. Each body is `return c.quantity(...)`, for example `return c.quantity("eth_getBalance", addr, "latest")`. `"latest"` asks for the balance at the newest block, and a block number in hex would ask for an older one. `Balance` and `GasPrice` return wei, and converting to ether or gwei is `main.go`'s job.

### 4.3 Test the methods

This task tests all three in one table by storing a function in each row.

```go
cases := []struct {
	name   string
	result string
	call   func(c *Client) (string, error)
	want   string
}{
	{"block", "0x1b4", func(c *Client) (string, error) { return c.BlockNumber() }, "436"},
	// add balance and gas rows
}
```

The `call` field holds a function, which lets each row call a different method with the same loop body. Add a `balance` row that calls `c.Balance("0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed")` with result `0xde0b6b3a7640000` and want `1000000000000000000`, and a `gas` row with result `0x3b9aca00` and want `1000000000`. In the loop, build the fake reply by joining strings, `` `{"jsonrpc":"2.0","id":1,"result":"` + tc.result + `"}` ``, start `fakeNode` with status 200, and compare `tc.call(NewClient(srv.URL, time.Second))` against `tc.want`.

Add one more small test where the fake node returns `"0xzz"` and `GasPrice` must return an error. It checks that `quantity` really passes the result through `ParseQuantity`.

Done when `go test ./rpc` passes.

## Step 5: command line

This step wires `rpc` and your ethkit packages into `main.go` in five small tasks.

`main.go` follows the same shape as ethkit's, with `os.Args` routing, `usage` and `fail`, so copy those two helpers across and change the usage text. It holds the only logic in the project that `go test` does not cover, which is why task 5.5 checks it by hand.

### 5.1 Route the subcommands

This task sets up the switch with all three subcommands.

Write `usage` with three lines, `ethquery block`, `ethquery balance <address>` and `ethquery gas`. In `main`, call `usage()` when `len(os.Args) < 2`, then `switch os.Args[1]` with cases `"block"`, `"balance"` and `"gas"` and the same `default` as ethkit. Check the argument count first in each case: `block` and `gas` take nothing, so `len(os.Args)` must be 2, and `balance` must be 3.

Run `go run . hello` and see the unknown-command message.

### 5.2 Connect to the node

This task reads the node URL from the environment and turns it into a client.

```go
func connect() *rpc.Client {
	url := os.Getenv("ETH_RPC_URL")
	if url == "" {
		fail(errors.New("ETH_RPC_URL is not set"))
	}
	return rpc.NewClient(url, 10*time.Second)
}
```

`os.Getenv` returns an empty string when the variable is not set. Each case calls `connect()` after its argument check rather than once at the top of `main`, so `ethquery hello` reports the unknown command even when no URL is set. The tradeoff is three calls instead of one.

In `case "block":`, call `connect().BlockNumber()`, handle the error with `fail`, and print the number. Run `go run . block` and compare with what `printf '%d\n'` gave you in task 1.3.

### 5.3 The balance subcommand

This task connects the address check and unit converter you built in ethkit.

Add ethkit to the module with `go get github.com/i3arba/ethkit`. ethkit has no version tag, so Go records a pseudo-version, `v0.0.0-` followed by the commit date and hash, which pins that exact commit. The tradeoff is an unreadable version string. Tagging ethkit `v0.1.0` and running `go get github.com/i3arba/ethkit@v0.1.0` gives a clean one, if you want it. `go.sum` also appears, holding a hash of every downloaded module so a changed download is caught, like a lock file.

Import `"github.com/i3arba/ethkit/address"` and `"github.com/i3arba/ethkit/units"`, then do four things in `case "balance":`, in order.

1. Save the typed address as `addr := os.Args[2]` and run `checked, err := address.ToChecksum(addr)`, which rejects anything that is not an address before any request goes out.
2. Enforce the EIP-55 rule. An all-lowercase address carries no checksum and is accepted, but an address with capitals must match the checksummed form exactly, otherwise a typo slipped in. So when `addr != strings.ToLower(addr)` and `addr != checked`, fail with a message that suggests the correct form, such as `bad checksum, did you mean 0x...?`.
3. Call `connect().Balance(checked)`.
4. Convert with `units.Convert(wei, "wei", "ether")` and print it with `fmt.Println(ether, "ETH")`, which puts a space between the two values.

The rule in point 2 has one cost. EIP-55 also allows an address written entirely in capitals, and this check rejects it, since an all-capitals address is almost never seen in practice.

### 5.4 The gas subcommand

This task adds the last subcommand, which follows the balance pattern without the address part.

Call `connect().GasPrice()`, convert from wei to gwei with `units.Convert`, and print it followed by `gwei`. Gas prices on mainnet are often below 1 gwei now, so expect something like `0.073887492 gwei`, and `Convert` keeps every digit.

### 5.5 Try it by hand

This task checks every path through `main` once, including the failures.

Run `go build`, then each command below, with `echo $?` after it for the exit code. Rows that start with `ETH_RPC_URL=...` set the variable for that one command only. Block numbers, balances and gas prices change constantly, so those rows only need the right shape.

| Command | Prints | Exit code |
|---|---|---|
| `./ethquery` | the usage text | 1 |
| `./ethquery hello` | `unknown command: "hello"` and the usage text | 1 |
| `./ethquery balance` | the usage text | 1 |
| `ETH_RPC_URL= ./ethquery block` | `error: ETH_RPC_URL is not set` | 1 |
| `ETH_RPC_URL=http://127.0.0.1:1 ./ethquery block` | `error: calling eth_blockNumber:` and `connection refused` | 1 |
| `./ethquery block` | a block number such as `26545839` | 0 |
| `./ethquery gas` | an amount followed by `gwei` | 0 |
| `./ethquery balance 0xd8da6bf26964af9d7eed9e03e53415d37aa96045` | an amount followed by `ETH` | 0 |
| `./ethquery balance 0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045` | the same amount | 0 |
| `./ethquery balance 0xd8DA6BF26964aF9D7eEd9e03E53415D37aA96045` | `error: bad checksum, did you mean 0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045?` | 1 |
| `./ethquery balance 0x1234` | `error:` followed by your ethkit too-short message | 1 |

The address is vitalik.eth's. The third balance row changes one letter's case (`dA` became `DA`), the typo EIP-55 exists to catch. The last row never reaches the network, which you can confirm by running it with `ETH_RPC_URL=http://127.0.0.1:1` in front and getting the same message.

Done when every row matches.

## Done for the whole project

The project is finished when all of these hold.

- `go test ./...` passes, also with Wi-Fi off.
- `go test -fuzz=FuzzParseQuantity -fuzztime=30s ./rpc` finds nothing.
- `go vet ./...` reports nothing and `gofmt -l .` prints no file names.
- Every row in task 5.5 matches.
- `git status` never lists `.env`, and `grep -rnE 'https?://' --include='*.go' .` prints nothing, so no node URL lives in the code.

A commit per step keeps the history readable, as in ethkit.
