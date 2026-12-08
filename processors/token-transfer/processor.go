// Package token_transfer provides an origin processor for Stellar token transfer events.
package token_transfer

import (
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/stellar/go-stellar-sdk/asset"
	"github.com/stellar/go-stellar-sdk/processors/token_transfer"
	"github.com/stellar/go-stellar-sdk/xdr"
	"github.com/withObsrvr/nebu/pkg/processor"
	"github.com/withObsrvr/nebu/pkg/processor/ledgerread"

	ttpb "github.com/withObsrvr/nebu-processor-registry/processors/token-transfer/proto"
)

// Origin is an origin processor that wraps Stellar's token_transfer.EventsProcessor.
// It consumes ledgers and emits our own TokenTransferEvent protobuf messages.
type Origin struct {
	passphrase string
	eventsProc *token_transfer.EventsProcessor
	emitter    *processor.Emitter[*ttpb.TokenTransferEvent]
}

// NewOrigin creates a new token transfer origin processor.
// The passphrase should be the network passphrase (e.g., network.PublicNetworkPassphrase).
func NewOrigin(passphrase string) *Origin {
	return NewOriginWithUnifiedEvents(passphrase, false)
}

// NewOriginWithUnifiedEvents creates an origin processor using Stellar's
// unified-events stream when enabled. The input ledgers must contain that
// stream; otherwise the SDK can return no events. Leave it disabled for
// general-purpose ledger processing.
func NewOriginWithUnifiedEvents(passphrase string, unifiedEvents bool) *Origin {
	eventsProc := token_transfer.NewEventsProcessor(passphrase)
	if unifiedEvents {
		eventsProc = token_transfer.NewEventsProcessorForUnifiedEvents(passphrase)
	}
	return &Origin{
		passphrase: passphrase,
		eventsProc: eventsProc,
		emitter:    processor.NewEmitter[*ttpb.TokenTransferEvent](1024),
	}
}

// Name implements processor.Processor.
func (o *Origin) Name() string {
	return "stellar/token-transfer"
}

// Type implements processor.Processor.
func (o *Origin) Type() processor.Type {
	return processor.TypeOrigin
}

// Out returns the output channel for consuming emitted events.
// This is useful when embedding this processor in a single-process pipeline.
func (o *Origin) Out() <-chan *ttpb.TokenTransferEvent {
	return o.emitter.Out()
}

// Close closes the emitter, signaling that no more events will be produced.
func (o *Origin) Close() {
	o.emitter.Close()
}

// extractAssetInfo extracts asset code and issuer from Stellar SDK Asset
func extractAssetInfo(a *asset.Asset) (assetType, assetCode, assetIssuer string) {
	if a == nil {
		return "", "", ""
	}

	// Check if it's a native asset (XLM)
	if a.GetNative() {
		return "native", "XLM", ""
	}

	// Otherwise it's an issued asset
	if issuedAsset := a.GetIssuedAsset(); issuedAsset != nil {
		return "issued", issuedAsset.GetAssetCode(), issuedAsset.GetIssuer()
	}

	return "", "", ""
}

func convertMuxedInfo(info *token_transfer.MuxedInfo) *ttpb.MuxedInfo {
	if info == nil {
		return nil
	}

	switch content := info.Content.(type) {
	case *token_transfer.MuxedInfo_Text:
		return &ttpb.MuxedInfo{Content: &ttpb.MuxedInfo_Text{Text: content.Text}}
	case *token_transfer.MuxedInfo_Id:
		return &ttpb.MuxedInfo{Content: &ttpb.MuxedInfo_Id{Id: content.Id}}
	case *token_transfer.MuxedInfo_Hash:
		return &ttpb.MuxedInfo{Content: &ttpb.MuxedInfo_Hash{Hash: append([]byte(nil), content.Hash...)}}
	default:
		return nil
	}
}

// convertEvent converts a Stellar SDK TokenTransferEvent to our proto event,
// adding the InSuccessfulTx field and the ledger's close time.
//
// closeTimeMs comes from the ledger rather than from sdkEvent.Meta.ClosedAt.
// The SDK builds that field as timestamppb.New(tx.Ledger.ClosedAt()), and
// LedgerCloseMeta.ClosedAt() is time.Unix(LedgerCloseTime(), 0) -- whole
// seconds. The protobuf Timestamp can carry sub-second precision, which is why
// reading it looked safe, but the value put into it has already lost it: on
// testnet ledger 5727700, whose true close time is 1794662144916, the SDK's
// meta says 1794662144000 and this processor emitted "...44.000Z". Three
// decimal places of false precision are worse than none, because the proto
// comment tells consumers to prefer closed_at over closed_at_unix for exactly
// the ordering CAP-88 breaks.
func convertEvent(sdkEvent *token_transfer.TokenTransferEvent, inSuccessfulTx bool, closeTimeMs int64, networkID string, eventIndex uint32) *ttpb.TokenTransferEvent {
	if sdkEvent == nil || sdkEvent.Meta == nil {
		return nil
	}

	// Convert operation index (handle optional field)
	var opIndex uint32
	var opIndexValue *uint32
	if sdkEvent.Meta.OperationIndex != nil {
		opIndex = *sdkEvent.Meta.OperationIndex
		opIndexValue = &opIndex
	}

	// Convert metadata
	meta := &ttpb.EventMeta{
		LedgerSequence: sdkEvent.Meta.LedgerSequence,
		// Seconds, as the field has always meant: closeTimeMs/1000 is the
		// same value the SDK's truncated timestamp gave, so existing
		// consumers see no change.
		ClosedAtUnix:        closeTimeMs / 1000,
		ClosedAt:            processor.FormatCloseTimeRFC3339(closeTimeMs),
		TxHash:              sdkEvent.Meta.TxHash,
		TransactionIndex:    sdkEvent.Meta.TransactionIndex,
		OperationIndex:      opIndex,
		OperationIndexValue: opIndexValue,
		ContractAddress:     sdkEvent.Meta.ContractAddress,
		ToMuxedInfo:         convertMuxedInfo(sdkEvent.Meta.ToMuxedInfo),
		InSuccessfulTx:      inSuccessfulTx,
		EventIndex:          eventIndex,
	}
	meta.EventId = fmt.Sprintf("%s:%d:%s:%d", networkID, meta.LedgerSequence, meta.TxHash, eventIndex)

	// Create our proto event
	pbEvent := &ttpb.TokenTransferEvent{
		Meta: meta,
	}

	// Convert event type
	switch ev := sdkEvent.Event.(type) {
	case *token_transfer.TokenTransferEvent_Transfer:
		assetType, assetCode, assetIssuer := extractAssetInfo(ev.Transfer.Asset)
		pbEvent.Event = &ttpb.TokenTransferEvent_Transfer{
			Transfer: &ttpb.Transfer{
				From:        ev.Transfer.From,
				To:          ev.Transfer.To,
				AssetCode:   assetCode,
				AssetIssuer: assetIssuer,
				Amount:      ev.Transfer.Amount,
				AssetType:   assetType,
			},
		}
	case *token_transfer.TokenTransferEvent_Mint:
		assetType, assetCode, assetIssuer := extractAssetInfo(ev.Mint.Asset)
		pbEvent.Event = &ttpb.TokenTransferEvent_Mint{
			Mint: &ttpb.Mint{
				To:          ev.Mint.To,
				AssetCode:   assetCode,
				AssetIssuer: assetIssuer,
				Amount:      ev.Mint.Amount,
				AssetType:   assetType,
			},
		}
	case *token_transfer.TokenTransferEvent_Burn:
		assetType, assetCode, assetIssuer := extractAssetInfo(ev.Burn.Asset)
		pbEvent.Event = &ttpb.TokenTransferEvent_Burn{
			Burn: &ttpb.Burn{
				From:        ev.Burn.From,
				AssetCode:   assetCode,
				AssetIssuer: assetIssuer,
				Amount:      ev.Burn.Amount,
				AssetType:   assetType,
			},
		}
	case *token_transfer.TokenTransferEvent_Clawback:
		assetType, assetCode, assetIssuer := extractAssetInfo(ev.Clawback.Asset)
		pbEvent.Event = &ttpb.TokenTransferEvent_Clawback{
			Clawback: &ttpb.Clawback{
				From:        ev.Clawback.From,
				AssetCode:   assetCode,
				AssetIssuer: assetIssuer,
				Amount:      ev.Clawback.Amount,
				AssetType:   assetType,
			},
		}
	case *token_transfer.TokenTransferEvent_Fee:
		assetType, assetCode, assetIssuer := extractAssetInfo(ev.Fee.Asset)
		pbEvent.Event = &ttpb.TokenTransferEvent_Fee{
			Fee: &ttpb.Fee{
				From:        ev.Fee.From,
				AssetCode:   assetCode,
				AssetIssuer: assetIssuer,
				Amount:      ev.Fee.Amount,
				AssetType:   assetType,
			},
		}
	}

	return pbEvent
}

// ProcessLedger implements processor.Origin. It extracts token
// transfer events from the ledger and emits them. Per-ledger errors
// are reported via processor.ReportWarning; the pipeline continues
// (streams-never-throw).
func (o *Origin) ProcessLedger(ctx context.Context, ledger xdr.LedgerCloseMeta) {
	ledgerSeq := ledger.LedgerSequence()

	// Read the close time once, from the ledger, and hand it to every event
	// built from it. processor.LedgerCloseTimeMs covers both Protocol 30 union
	// arms and promotes a pre-Protocol-30 whole second.
	closeTimeMs := processor.LedgerCloseTimeMs(ledger)

	// AllTransactions rather than Transactions, because of what this map is
	// for. An event whose hash is missing from it falls through to the
	// `successful := true` default below, so a partial read would not drop
	// events — it would report failed transfers as successful. Transactions
	// skips an unreadable transaction and carries on, and that skip is
	// invisible at a lookup, so the only safe answer to an incomplete read
	// is to decline the ledger. The problem has already been reported.
	transactions, ok := ledgerread.AllTransactions(ctx, o.Name(), o.passphrase, ledger)
	if !ok {
		return
	}

	txSuccessMap := make(map[string]bool, len(transactions))
	for _, tx := range transactions {
		txSuccessMap[tx.Result.TransactionHash.HexString()] = tx.Result.Successful()
	}

	// Extract events from the ledger using Stellar SDK
	sdkEvents, err := o.eventsProc.EventsFromLedger(ledger)
	if err != nil {
		processor.ReportWarning(ctx, o.Name(),
			fmt.Errorf("ledger %d: extract events: %w", ledgerSeq, err))
		return
	}

	// Convert SDK events to our proto events with InSuccessfulTx field
	networkID := sha256.Sum256([]byte(o.passphrase))
	networkIDHex := fmt.Sprintf("%x", networkID[:])
	eventIndexes := make(map[string]uint32)
	for _, sdkEvent := range sdkEvents {
		successful := true // Default to true
		if sdkEvent.Meta != nil {
			if found, ok := txSuccessMap[sdkEvent.Meta.TxHash]; ok {
				successful = found
			}
		}

		var eventIndex uint32
		if sdkEvent != nil && sdkEvent.Meta != nil {
			eventIndex = eventIndexes[sdkEvent.Meta.TxHash]
			eventIndexes[sdkEvent.Meta.TxHash] = eventIndex + 1
		}
		pbEvent := convertEvent(sdkEvent, successful, closeTimeMs, networkIDHex, eventIndex)
		if pbEvent == nil {
			continue
		}

		select {
		case <-ctx.Done():
			return
		default:
			o.emitter.Emit(pbEvent)
		}
	}
}
