# Contract Events Processor

Extract all contract events from Stellar ledgers.

## Overview

The contract-events processor is an **origin processor** that extracts ALL contract events from Stellar ledgers, including:

- Token transfers (native, issued assets, Soroban tokens)
- Contract fee events
- Swaps, deposits, withdrawals
- Any custom contract event

Unlike the `token-transfer` processor which focuses on SEP-41 token events, `contract-events` captures all contract activity on the network.

## Features

- ✅ Extracts all contract events from ledgers
- ✅ Decodes ScVal topics and data to JSON
- ✅ Auto-detects common event types (transfer, mint, swap, etc.)
- ✅ Includes diagnostic events for debugging
- ✅ Supports both operation-level and transaction-level events
- ✅ V3/V4 ledger format compatibility via Stellar SDK
- ✅ Tracks successful and failed transactions
- ✅ Full network passphrase support (mainnet/testnet)

## Installation

```bash
# Install globally
go install github.com/withObsrvr/nebu-processor-registry/processors/contract-events/cmd/contract-events@latest

# Or use nebu install
nebu install contract-events
```

## Usage

### Basic Usage

```bash
# Process ledger range
contract-events --start-ledger 60200000 --end-ledger 60200100

# Stream continuously (unbounded)
contract-events --start-ledger 60269740

# Read from stdin
nebu fetch 60200000 60200100 | contract-events
```

### With nebu CLI

```bash
# Using nebu run (once added to registry)
nebu run origin contract-events --start-ledger 60269740 --end-ledger 60269742

# Pipe to transforms
nebu run origin contract-events --start-ledger 60200000 --end-ledger 60200100 | \
  jq 'select(.eventType == "swap")' | \
  json-file-sink --out swaps.jsonl
```

### Filter by Event Type

```bash
# Filter for transfer events only
contract-events --start-ledger 60200000 --end-ledger 60200100 | \
  jq 'select(.eventType == "transfer")'

# Filter for specific contract
contract-events --start-ledger 60200000 --end-ledger 60200100 | \
  jq 'select(.contractId == "CAS3J7GYLGXMF6TDJBBYYSE3HQ6BBSMLNUQ34T6TZMYMW2EVH34XOWMA")'

# Filter for successful transactions only
contract-events --start-ledger 60200000 --end-ledger 60200100 | \
  jq 'select(.inSuccessfulTx == true)'
```

## Output Schema

Each event is output as a JSON object with the following fields:

```json
{
  "_schema": "nebu.contract_events.v1",
  "_nebu_version": "v0.8.1",
  "network": "pubnet",
  "timestamp": "1765158311",
  "ledgerSequence": 60200000,
  "transactionHash": "03c7f2dcef7a293684323b503fa676c9064ab9a8397401cb47fad76269a91168",
  "contractId": "CCW67TSZV3SSS2HXMBQ5JFGCKJNXKZM7UQUWUZPUTHXSTZLEO7SJMI75",
  "type": "CONTRACT",
  "eventType": "transfer",
  "topicDecoded": [
    {
      "symbolValue": "transfer"
    },
    {
      "addressValue": "GBO2MHMZCIZB5X5MHDG5IJLBVFBNMZEGI3VGFAGXICJNIYLYRKHIN3N7"
    },
    {
      "addressValue": "GBDUWEUKBQWWC65DIBSCYGGONHTLGVXSPYWV2VNMT3QUIPIWXZQCR636"
    },
    {
      "stringValue": "USDC:GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN"
    }
  ],
  "dataDecoded": {
    "i128Value": "0x00000000000000000000000000000000000000000000000000000000030bb960"
  },
  "closedAt": "2025-12-08T01:45:11.000Z",
  "topicXdr": [
    "AAAADwAAAAh0cmFuc2Zlcg==",
    "AAAAEgAAAAAAAAAAXaYdmRIyHt+sOM3UJWGpQtZkhkbqYoDXQJLUYXiKjoY=",
    "AAAAEgAAAAAAAAAAR0sSigwtYXujQGQsGM5p5rNW8n4tXVWsnuFEPRa+YCg=",
    "AAAADgAAAD1VU0RDOkdBNVpTRUpZQjM3SlJDNUFWQ0lBNU1PUDRSSFRNMzM1WDJLR1gzSUhPSkFQUDVSRTM0SzRLWlZOAAAA"
  ],
  "dataXdr": "AAAACgAAAAAAAAAAAAAAAAMLuWA=",
  "inSuccessfulTx": true,
  "eventIndex": 0,
  "operationIndex": 0,
  "diagnosticEvents": [],
  "networkPassphrase": "Public Global Stellar Network ; September 2015",
  "transactionIndex": 6
}
```

### Schema Fields

Field names are camelCase. As usual for protobuf JSON, 64-bit integers are strings.

| Field | JSON type | Description |
|-------|-----------|-------------|
| `_schema` | string | Schema identifier, `nebu.contract_events.v1` |
| `_nebu_version` | string | nebu version the processor was built with |
| `network` | string | Network label derived from the ledger data (e.g., `pubnet`) |
| `timestamp` | string | Ledger close time (Unix seconds). Deprecated, prefer `closedAt` |
| `closedAt` | string | Ledger close time (RFC 3339 UTC, millisecond precision) |
| `ledgerSequence` | number | Ledger sequence number |
| `transactionHash` | string | Transaction hash |
| `transactionIndex` | number | Transaction index within the ledger |
| `contractId` | string | Contract ID (strkey encoded) |
| `type` | string | Event classification. Always `"CONTRACT"`, since system events are skipped |
| `eventType` | string | Detected event type from topics (e.g., "transfer", "swap") |
| `topicDecoded` | array | Decoded topics, each a [decoded value](#decoded-values) |
| `dataDecoded` | object | Decoded event data, as a [decoded value](#decoded-values) |
| `topicXdr` | array | Source XDR of each topic (base64), in the same order as `topicDecoded` |
| `dataXdr` | string | Source XDR of the event data (base64) |
| `inSuccessfulTx` | boolean | Whether the transaction succeeded |
| `eventIndex` | number | Event index within its operation, or among the transaction-level events |
| `operationIndex` | number | Operation index (-1 for transaction-level events) |
| `diagnosticEvents` | array | Diagnostic events (empty if none) |
| `networkPassphrase` | string | Network passphrase |

### Decoded Values

Topics and data are objects with a single key naming the value's type, not plain values:

| Example | Notes |
|---------|-------|
| `{"symbolValue": "transfer"}` | Also `stringValue`, `boolValue` |
| `{"addressValue": "GBO2..."}` | Account or contract address |
| `{"u32Value": 7}` | Also `i32Value` |
| `{"u64Value": "6952519163801588163"}` | Decimal string. Also `i64Value`, `durationValue` |
| `{"i128Value": "0x0000...030bb960"}` | Hex string. Also `u128Value`, `u256Value`, `i256Value` |
| `{"bytesValue": "3q2+7w=="}` | Base64 |
| `{"vecValue": {"values": [...]}}` | Each item is a decoded value |
| `{"mapValue": {"entries": [{"key": ..., "val": ...}]}}` | Keys and values are decoded values |
| `{"voidValue": {}}` | Void, or a value the processor could not decode |

For example, `.topicDecoded[0].symbolValue` reads the first topic when it is a symbol.

### Detected Event Types

The processor auto-detects common event types from the first topic:

- `transfer` - Asset transfer between accounts
- `mint` - New token issuance
- `burn` - Token destruction
- `swap` - Token swap/trade
- `deposit` - Liquidity deposit
- `withdraw` - Liquidity withdrawal
- `stake` - Staking operation
- `unstake` - Unstaking operation
- `claim` - Reward claim
- `approval` - Token approval
- `fee` - Fee collection
- And more...

If the event type isn't recognized, the first symbol topic is used as the event type.

## Input Modes

### 1. RPC Mode (Default)

Fetch ledgers from Stellar RPC:

```bash
contract-events --start-ledger 60200000 --end-ledger 60200100
```

**Flags:**
- `--rpc-url` - RPC endpoint (default: mainnet)
- `--network` - Network passphrase ("mainnet" or "testnet")
- `--start-ledger` - Start ledger sequence (required)
- `--end-ledger` - End ledger sequence (0 for unbounded)

### 2. stdin Mode

Read XDR ledgers from stdin:

```bash
cat ledgers.xdr | contract-events
```

### 3. File Mode

Read XDR ledgers from file:

```bash
contract-events ledgers.xdr
```

## Environment Variables

- `NEBU_RPC_URL` - Override RPC endpoint
- `NEBU_NETWORK` - Override network ("mainnet", "testnet", or full passphrase)
- `NEBU_RPC_AUTH` - Authentication header (e.g., "Api-Key YOUR_KEY")

## Examples

### Find All Swap Events

```bash
contract-events --start-ledger 60200000 --end-ledger 60200100 | \
  jq 'select(.eventType == "swap")' | \
  jq '{contract: .contractId, topics: .topicDecoded, data: .dataDecoded}'
```

### Track Contract Activity

```bash
# Monitor a specific contract
contract-events --start-ledger 60269740 | \
  jq 'select(.contractId == "CAS3J7GYLGXMF6TDJBBYYSE3HQ6BBSMLNUQ34T6TZMYMW2EVH34XOWMA")'
```

### Save to Database

```bash
contract-events --start-ledger 60200000 --end-ledger 60200100 | \
  your-database-sink
```

## Comparison with token-transfer

| Feature | contract-events | token-transfer |
|---------|----------------|----------------|
| Event Coverage | All contract events | SEP-41 token events only |
| Event Types | transfer, mint, swap, fee, custom, etc. | transfer, mint, burn, clawback, fee |
| Output Format | Generic contract event | Token-specific event |
| Use Case | General contract monitoring | Token-focused indexing |
| Performance | Captures everything | Optimized for tokens |

**When to use contract-events:**
- Monitoring all contract activity
- DEX/swap tracking
- Custom contract events
- General-purpose indexing

**When to use token-transfer:**
- Token-focused indexing
- SEP-41 compliant transfers only
- Optimized token event processing

## Performance

The processor:
- Streams ledgers efficiently with buffered channels
- Only processes Soroban transactions (skips non-contract txs)
- Decodes ScVals lazily
- Supports unbounded streaming for real-time monitoring

## Development

```bash
# Build
go build -o bin/contract-events ./cmd/contract-events

# Run tests
go test ./...

# Install locally
go install ./cmd/contract-events
```

## License

Apache 2.0

## Maintainer

OBSRVR - https://withobsrvr.com
