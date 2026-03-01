# pft-memo-decoder

A Go CLI tool that decodes Post Fiat XRPL transaction memo fields from hex-encoded protobuf into human-readable JSON.

## What it does

XRPL transactions in the Post Fiat network carry memo fields with hex-encoded protobuf pointers:

- **MemoType**: `70662e707472` = `"pf.ptr"` (Post Fiat pointer)
- **MemoFormat**: `7634` = `"v4"` (version 4)
- **MemoData**: protobuf-encoded pointer containing a CID (IPFS content identifier), target, kind, schema version, and flags

This tool decodes those memos into structured JSON.

## Install

```bash
# Clone and build
git clone https://github.com/parshantdeep/pft-memo-decoder.git
cd pft-memo-decoder
go build -o pft-memo-decoder .

# Or install directly
go install github.com/parshantdeep/pft-memo-decoder@latest
```

Requires Go 1.21+.

## Usage

### Decode a hex-encoded MemoData field

```bash
pft-memo-decoder decode --hex 0a3b6261666b726569646b677537657777646e7a6e37767934637267623461796a367a346671326878633663766f74786866637373793635656565723410011803200140017e027634
```

Output:

```json
{
  "cid": "bafkreidkgu7ewwdnzn7vy4crgb4ayj6z4fq2hxc6cvotxhfcssy65eeer4",
  "target": 1,
  "target_name": "evidence",
  "kind": 3,
  "kind_name": "evidence",
  "schema_version": 1,
  "flags": 1
}
```

### Watch live transactions for a wallet

```bash
pft-memo-decoder watch --address rKHwwPqA7EKaeaTbRJ6DfbhLUarSXshcfK
```

This subscribes to the Post Fiat testnet WebSocket and prints decoded memos in real time. Use `--compact` for one JSON object per line (useful for piping).

```bash
pft-memo-decoder watch --address rKHwwPqA7EKaeaTbRJ6DfbhLUarSXshcfK --compact
```

### Look up a specific transaction

```bash
pft-memo-decoder tx --hash <transaction_hash>
```

### Custom WebSocket URL

All commands accept `--ws-url` to override the default endpoint:

```bash
pft-memo-decoder watch --address rXXX --ws-url wss://custom-node.example.com
```

## Protobuf wire format

The MemoData is raw protobuf (no `.proto` file needed). The decoder handles the wire format directly:

| Field | Wire Type | Protobuf Type | Description |
|-------|-----------|---------------|-------------|
| 1     | 2 (len)   | bytes/string  | CID (IPFS content identifier, starts with `bafkrei...`) |
| 2     | 0 (varint)| uint64        | Target: 1=evidence, 2=verification |
| 3     | 0 (varint)| uint64        | Kind: 1=url, 2=text, 3=evidence, 4=verification_response |
| 4     | 0 (varint)| uint64        | Schema version |
| 5/8   | 0 (varint)| uint64        | Flags |

Unknown fields are captured in `raw_fields` for forward compatibility.

## Project structure

```
pft-memo-decoder/
├── main.go                  # Entry point
├── cmd/
│   ├── root.go              # Cobra root command + global flags
│   ├── watch.go             # watch: real-time WebSocket subscription
│   ├── decode.go            # decode: hex string → JSON
│   └── tx.go                # tx: single transaction lookup
├── internal/
│   ├── decoder/
│   │   └── memo.go          # Protobuf wire format decoder
│   ├── xrpl/
│   │   ├── client.go        # WebSocket client (gorilla/websocket)
│   │   └── types.go         # XRPL request/response types
│   └── display/
│       └── json.go          # JSON formatting and output
├── go.mod
├── go.sum
└── README.md
```

## Dependencies

- [gorilla/websocket](https://github.com/gorilla/websocket) — WebSocket client
- [spf13/cobra](https://github.com/spf13/cobra) — CLI framework

## License

MIT
