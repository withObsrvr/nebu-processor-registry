// Package main provides a standalone CLI for the asset-filter transform processor.
//
// This processor filters token transfer events by asset code and optionally issuer.
// It generalizes usdc-filter to work with any Stellar asset.
//
// Usage:
//
//	# Filter for AQUA transfers
//	token-transfer --start-ledger 60200000 | asset-filter --code AQUA
//
//	# Filter for XLM (native asset)
//	token-transfer --start-ledger 60200000 | asset-filter --native
//
//	# Filter by code and issuer
//	token-transfer --start-ledger 60200000 | asset-filter --code USDC --issuer GA5Z...
package main

import (
	"github.com/spf13/cobra"
	"github.com/withObsrvr/nebu/pkg/processor/cli"
)

var version = "0.1.0"

var (
	assetCodes  []string
	assetIssuer string
	nativeOnly  bool
)

func main() {
	config := cli.TransformConfig{
		Name:        "asset-filter",
		Description: "Filter token transfer events by asset code",
		Version:     version,
	}

	cli.RunTransformCLI(config, filterByAsset, addFlags)
}

func addFlags(cmd *cobra.Command) {
	cmd.Flags().StringArrayVar(&assetCodes, "code", nil, "Asset code to filter for (repeatable, e.g., USDC, AQUA)")
	cmd.Flags().StringVar(&assetIssuer, "issuer", "", "Asset issuer to filter for (optional, narrows match)")
	cmd.Flags().BoolVar(&nativeOnly, "native", false, "Filter for native XLM only")
}

// filterByAsset filters events to only include those matching specified assets.
func filterByAsset(event map[string]interface{}) map[string]interface{} {
	// No filters configured — pass everything through
	if len(assetCodes) == 0 && !nativeOnly {
		return event
	}

	// Build a set of codes to match
	codeSet := make(map[string]bool, len(assetCodes))
	for _, c := range assetCodes {
		codeSet[c] = true
	}

	// Check each event type that carries asset info
	for _, key := range []string{"transfer", "mint", "burn", "clawback"} {
		nested, ok := event[key].(map[string]interface{})
		if !ok {
			continue
		}

		if matchesAsset(nested, codeSet) {
			return event
		}
	}

	return nil
}

// assetInfo is the asset identity carried by an event, independent of which
// wire shape it arrived in.
type assetInfo struct {
	code   string
	issuer string
	native bool
}

// matchesAsset reports whether an event payload (the value under "transfer",
// "mint", ...) carries an asset selected by the configured flags.
func matchesAsset(payload map[string]interface{}, codeSet map[string]bool) bool {
	asset, ok := extractAsset(payload)
	if !ok {
		return false
	}

	// --native takes precedence over --code and --issuer
	if nativeOnly {
		return asset.native
	}

	if !codeSet[asset.code] {
		return false
	}

	return assetIssuer == "" || asset.issuer == assetIssuer
}

// extractAsset reads the asset from an event payload. Current token-transfer
// output carries flat assetCode/assetIssuer/assetType fields; the older shape
// nests them under "asset".
func extractAsset(payload map[string]interface{}) (assetInfo, bool) {
	if code, ok := payload["assetCode"].(string); ok {
		issuer, hasIssuer := payload["assetIssuer"].(string)
		native := false
		if assetType, _ := payload["assetType"].(string); assetType != "" {
			native = assetType == "native"
		} else {
			// Flat output from before assetType was added: native XLM is the
			// only asset emitted with an empty issuer. The code alone is not
			// enough, since anyone can issue an asset with code XLM.
			native = code == "XLM" && hasIssuer && issuer == ""
		}
		return assetInfo{code: code, issuer: issuer, native: native}, true
	}

	asset, ok := payload["asset"].(map[string]interface{})
	if !ok {
		return assetInfo{}, false
	}

	if isNestedNative(asset) {
		return assetInfo{native: true}, true
	}

	issued, ok := asset["issuedAsset"].(map[string]interface{})
	if !ok {
		return assetInfo{}, false
	}
	code, ok := issued["assetCode"].(string)
	if !ok {
		return assetInfo{}, false
	}
	issuer, _ := issued["issuer"].(string)
	return assetInfo{code: code, issuer: issuer}, true
}

// isNestedNative recognises the native markers of the older nested shape.
// protojson renders the Stellar SDK's Asset.native field as a boolean; the
// object and "type" spellings were already accepted and are kept.
func isNestedNative(asset map[string]interface{}) bool {
	switch native := asset["native"].(type) {
	case bool:
		if native {
			return true
		}
	case map[string]interface{}:
		if native != nil {
			return true
		}
	}
	assetType, _ := asset["type"].(string)
	return assetType == "native"
}
