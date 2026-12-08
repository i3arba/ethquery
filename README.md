# ethquery

ethquery is a small program you run in the terminal to ask the Ethereum network three simple questions: how many blocks it has so far, how much ether an address holds, and how much it currently costs to send a transaction.

## What it does

The program reads information from Ethereum and never changes anything. It cannot send money, needs no wallet, and never sees a private key.

Ethereum is run by many computers around the world, each called a node, that keep a copy of every transaction and answer questions about it. ethquery sends your question to one node and shows you the answer in plain numbers. Nodes reply with numbers written in hexadecimal, a way of counting in sixteens that looks like `0x1950eaf`, and with amounts in wei, the smallest unit of ether (1 ether is a 1 followed by 18 zeros in wei). ethquery turns those into an ordinary block number, an amount of ether, and a price in gwei, the unit network fees are usually quoted in (one billion wei).

## Why it exists

I'm a smart contract developer learning a programming language called Go, and this is the second of seven projects I'm building to learn it. The first, [ethkit](https://github.com/i3arba/ethkit), checks addresses and converts amounts without going online. ethquery reuses both of those jobs and adds the part that talks to the network. Tools like this already exist (Foundry's `cast` is the one I use every day), and the point is to build a small one myself with nothing but what Go provides out of the box. I wrote every line myself, and the step-by-step plan I followed is in [SPEC.md](SPEC.md).

## How to use it

You need Go installed, plus the web address of an Ethereum node. Companies such as Alchemy and Infura give these out for free after sign-up, and some public ones need no account at all. Install ethquery with one command.

```bash
go install github.com/i3arba/ethquery@latest
```

Then tell your terminal which node to use. The address often contains a personal key, which is why ethquery reads it from your terminal's settings instead of from a file someone could see.

```bash
export ETH_RPC_URL="your-node-address"
```

If you work from a copy of this project, the file `.env.example` shows the setting to fill in. Copy it to a file named `.env`, which is never uploaded, put your node address in it, and load it into your terminal.

```bash
cp .env.example .env
set -a && source .env && set +a
```

After that, you type `ethquery` and the question. Each example below shows the command and, underneath it, a sample answer. Yours will differ, since the network moves on every few seconds.

```bash
ethquery blockNumber
# 26582304

ethquery balance 0xd8da6bf26964af9d7eed9e03e53415d37aa96045
# 5.836636564042253784 ETH

ethquery gasPrice
# 0.196373845 gwei
```

When something is wrong, ethquery says what and stops. A mistyped address is caught before anything is sent, because Ethereum addresses carry a pattern of capital letters that breaks when a character changes.

```bash
ethquery balance 0xd8DA6BF26964aF9D7eEd9e03E53415D37aA96045
# error: bad checksum, did you mean 0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045?
```

## How it works

Each question is one short message to the node and one short reply, explained here without code.

The message is a few lines of text in a standard format called JSON-RPC that every Ethereum node understands. It names the question, such as "what is the latest block number?", and adds any details, such as which address to look up. The node replies with either the answer or an error explaining what went wrong, and ethquery checks for both. It also gives up after 10 seconds, so a node that stops responding cannot leave the program hanging.

The answers can be larger than computers normally expect. An ordinary account can hold more wei than the usual way of storing a number allows, so ethquery reads them with a kind of number that has no size limit, then hands them to the converter from ethkit to show them in ether or gwei without rounding.

## How it's tested

Tests are small programs that run ethquery's code with known inputs and check the answers automatically, and none of them use the internet.

Instead of a real node, each test starts a pretend one on the same computer that gives a reply chosen in advance. That makes it easy to check the awkward cases a real node rarely produces on demand, such as an error reply, a garbled reply, a node that is too slow, or no node at all. One more kind of test, called fuzzing, throws millions of random numbers at the code that reads hexadecimal and checks that every one comes back unchanged.

To run them yourself, from a copy of this project:

```bash
go test ./...
go test -fuzz=FuzzParseQuantity -fuzztime=30s ./rpc
```

## What's in this folder

The project is small, and each part has one job.

```
ethquery/
├── main.go        reads what you type and prints the answer
├── rpc/           talks to the node, and its tests
├── .env.example   the node setting to fill in, with a placeholder
└── SPEC.md        the step-by-step plan I followed
```
