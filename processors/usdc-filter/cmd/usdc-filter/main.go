// Package main provides a standalone CLI for the usdc-filter transform processor.
//
// This processor filters token transfer events for transfers of USDC issued by Circle.
// It reads JSON events from stdin and writes filtered events to stdout.
//
// Usage:
//
//	# Filter a file
//	cat events.jsonl | usdc-filter > usdc-events.jsonl
//
//	# Chain with origin processor
//	nebu fetch 60200000 60200100 | token-transfer | usdc-filter
//
//	# Full pipeline
//	token-transfer --start-ledger 60200000 --end-ledger 60200100 | \
//	  usdc-filter | \
//	  json-file-sink --out usdc-transfers.jsonl
package main

import (
	"github.com/withObsrvr/nebu/pkg/processor/cli"
)

var version = "0.1.0"

func main() {
	config := cli.TransformConfig{
		Name:        "usdc-filter",
		Description: "Filter token transfer events for USDC issued by Circle",
		Version:     version,
		SchemaID:    "nebu.token_transfer.v1",
	}

	cli.RunTransformCLI(config, filterUSDC, nil)
}

// circleIssuers are the accounts Circle issues USDC from. Anyone can issue a
// Stellar asset with code "USDC", so the code alone does not identify it.
var circleIssuers = map[string]bool{
	"GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN": true, // mainnet
	"GBBD47IF6LWK7P7MDEVSCWR7DPUWV3NY3DTQEVFL4NAT4AQH3ZLLFLA5": true, // testnet
}

// filterUSDC filters events to only include transfers of Circle's USDC.
// Returns the event if it's a USDC transfer, nil otherwise.
//
// token-transfer emits asset code and issuer directly on the transfer payload
// as transfer.assetCode and transfer.assetIssuer.
func filterUSDC(event map[string]interface{}) map[string]interface{} {
	transfer, ok := event["transfer"].(map[string]interface{})
	if !ok {
		return nil
	}
	if code, _ := transfer["assetCode"].(string); code != "USDC" {
		return nil
	}
	if issuer, _ := transfer["assetIssuer"].(string); !circleIssuers[issuer] {
		return nil
	}
	return event
}
