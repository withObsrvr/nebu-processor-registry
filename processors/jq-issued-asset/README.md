# Filter Nebu token transfers with a jq module

`cmd/jq-issued-asset/jq-lib/transfers.jq` exports `issued_asset(code; issuer)`. It matches
`nebu.token_transfer.v1` records with a transfer for both the requested
asset code and issuer. Matching records pass through as complete JSON
objects, including their event IDs and ledger provenance.

## Run the example

Install jq on PATH. Once the registry entry is on main, run `nebu install jq-issued-asset`. To try a checkout, run `go build -o jq-issued-asset ./cmd/jq-issued-asset` from this module.

Then save the output of a bounded Nebu `token-transfer` run
as `transfers.ndjson`. Set `ASSET_CODE` and `ASSET_ISSUER` to an issued
asset in those records. Then run:

```sh
jq-issued-asset --code "$ASSET_CODE" --issuer "$ASSET_ISSUER" \
  < transfers.ndjson > selected.ndjson
```

Or import the module directly:

```sh
jq -c -L ./cmd/jq-issued-asset/jq-lib --arg code "$ASSET_CODE" --arg issuer "$ASSET_ISSUER" '
  import "transfers" as transfers;
  transfers::issued_asset($code; $issuer)
' < transfers.ndjson
```

## Use it in a Flowctl stdio pipeline

Add the executable between `token-transfer` and the sink. Use an absolute
path if Flowctl runs from another working directory.

```yaml
processors:
  - id: issued-asset
    command: ["jq-issued-asset"]
    args: ["--code", "USDC", "--issuer", "<issuer for the selected network>"]
    input_event_types: ["nebu.token_transfer.v1"]
    output_event_types: ["nebu.token_transfer.v1"]
```

The executable embeds the jq module and invokes jq from PATH. It supports
`--help` and `--describe-json` and propagates jq errors. An empty match
is a successful filter run.
