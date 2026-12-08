// Package main provides a standalone CLI for the token-transfer processor.
//
// This binary can be installed and run independently of the nebu CLI:
//
//	# Install
//	go install github.com/withObsrvr/nebu-processor-registry/processors/token-transfer/cmd@latest
//
//	# Run
//	token-transfer --start-ledger 60200000 --end-ledger 60200100
//	cat ledgers.xdr | token-transfer
//	nebu fetch 60200000 60200100 | token-transfer
package main

import (
	"os"

	token_transfer_processor "github.com/withObsrvr/nebu-processor-registry/processors/token-transfer"
	ttpb "github.com/withObsrvr/nebu-processor-registry/processors/token-transfer/proto"
	"github.com/withObsrvr/nebu/pkg/processor/cli"
	"github.com/withObsrvr/nebu/pkg/runtime"
)

var version = "0.3.0"

func main() {
	unifiedEvents := false
	args := []string{os.Args[0]}
	for _, arg := range os.Args[1:] {
		if arg == "--unified-events" {
			unifiedEvents = true
			continue
		}
		args = append(args, arg)
	}
	os.Args = args

	config := cli.OriginConfig{
		Name:        "token-transfer",
		Description: "Stream token transfer events from Stellar ledgers (transfers, mints, burns, clawbacks, fees)",
		Version:     version,
		SchemaID:    "nebu.token_transfer.v1",
		Help: &cli.HelpConfig{
			Name:     "token-transfer",
			Short:    "Stream token transfer events from Stellar ledgers",
			Long:     "Extract transfers, mints, burns, clawbacks, and fees. By default, the processor derives events from ledger operations and changes. Use --unified-events only when every input ledger was produced with Stellar Core's EMIT_CLASSIC_EVENTS=true and BACKFILL_STELLAR_ASSET_EVENTS=true settings; ledgers without unified events can produce no output.",
			Version:  version,
			SchemaID: "nebu.token_transfer.v1",
			IsOrigin: true,
			Examples: []cli.HelpExample{
				{Comment: "Use the standard mode, compatible with all ledger types", Command: "token-transfer --start-ledger 60200000 --end-ledger 60200100"},
				{Comment: "Use only with ledgers containing CAP-67 unified events", Command: "token-transfer --unified-events --start-ledger 60200000 --end-ledger 60200100"},
			},
		},
		Hooks: []runtime.Hooks{
			progressHook(),
		},
	}

	cli.RunProtoOriginCLI(config, func(networkPass string) cli.ProtoOriginProcessor[*ttpb.TokenTransferEvent] {
		return token_transfer_processor.NewOriginWithUnifiedEvents(networkPass, unifiedEvents)
	})
}
