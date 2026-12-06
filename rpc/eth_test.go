package rpc

import (
	"testing"
	"time"
)

func TestMethods(t *testing.T) {
	cases := []struct {
		name   string
		result string
		call   func(c *Client) (string, error)
		want   string
	}{
		{"block", "0x1b4", func(c *Client) (string, error) { return c.BlockNumber() }, "436"},
		{"balance", "0xde0b6b3a7640000", func(c *Client) (string, error) { return c.Balance("0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed") }, "1000000000000000000"},
		{"gas", "0x3b9aca00", func(c *Client) (string, error) { return c.GasPrice() }, "1000000000"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Builds the reply the fake node will send
			reply := `{"jsonrpc":"2.0","id":1,"result":"` + tc.result + `"}`
			server := fakeNode(t, 200, reply)

			// Run this row's method on a client pointed at the fake node.
			client := NewClient(server.URL, time.Second)
			got, err := tc.call(client)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestMethodsError(t *testing.T) {
	cases := []struct {
		name   string
		result string
		call   func(c *Client) (string, error)
	}{
		{"gas", "0xzz", func(c *Client) (string, error) { return c.GasPrice() }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reply := `{"jsonrpc":"2.0","id":1,"result":"` + tc.result + `"}`
			server := fakeNode(t, 200, reply)

			client := NewClient(server.URL, time.Second)
			_, err := tc.call(client)

			if err == nil {
				t.Fatal("expected an error, got none")
			}
			t.Log(err)
		})
	}
}
