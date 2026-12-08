package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/i3arba/ethkit/address"
	"github.com/i3arba/ethkit/units"
	"github.com/i3arba/ethquery/rpc"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	switch os.Args[1] {

	case "blockNumber":
		if len(os.Args) != 2 {
			usage()
		}

		result, err := connect().BlockNumber()
		if err != nil {
			fail(err)
		}

		fmt.Println(result)

	case "balance":
		if len(os.Args) != 3 {
			usage()
		}

		addr := os.Args[2]

		checked, err := address.ToChecksum(addr)
		if err != nil {
			fail(err)
		}

		if addr != strings.ToLower(addr) && addr != checked {
			fail(fmt.Errorf("bad checksum, did you mean %s?", checked))
		}

		result, err := connect().Balance(checked)
		if err != nil {
			fail(err)
		}

		convertedAmount, err := units.Convert(result, "wei", "ether")
		if err != nil {
			fail(err)
		}

		fmt.Println(convertedAmount, "ETH")

	case "gasPrice":
		if len(os.Args) != 2 {
			usage()
		}

		result, err := connect().GasPrice()
		if err != nil {
			fail(err)
		}

		convertedAmount, err := units.Convert(result, "wei", "gwei")
		if err != nil {
			fail(err)
		}

		fmt.Println(convertedAmount, "gwei")

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %q\n", os.Args[1])
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, " ethquery blockNumber")
	fmt.Fprintln(os.Stderr, " ethquery balance <address>")
	fmt.Fprintln(os.Stderr, " ethquery gasPrice")
	os.Exit(1)
}

func fail(err error) {
	// If the called function errors, print the error
	fmt.Fprintln(os.Stderr, "error:", err)
	// Exit to stop the program.
	os.Exit(1)
}

func connect() *rpc.Client {
	url := os.Getenv("ETH_RPC_URL")
	if url == "" {
		fail(errors.New("ETH_RPC_URL is not set"))
	}
	return rpc.NewClient(url, 10*time.Second)
}
