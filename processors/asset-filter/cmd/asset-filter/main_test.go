package main

import (
	"encoding/json"
	"testing"
)

const (
	circle = "GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN"
	other  = "GDQPT65VSMG7PRBUV2GHPANXGNMOAHMUSDMNIIWE5QIVERCOX36WFYXS"
)

func TestFilterByAsset(t *testing.T) {
	const (
		flatUSDC      = `{"transfer":{"assetCode":"USDC","assetIssuer":"` + circle + `","assetType":"issued"}}`
		flatOtherUSDC = `{"transfer":{"assetCode":"USDC","assetIssuer":"` + other + `","assetType":"issued"}}`
		flatNative    = `{"transfer":{"assetCode":"XLM","assetIssuer":"","assetType":"native"}}`
		flatIssuedXLM = `{"transfer":{"assetCode":"XLM","assetIssuer":"` + other + `","assetType":"issued"}}`
		// Flat output from before assetType was added.
		untypedNative    = `{"transfer":{"assetCode":"XLM","assetIssuer":""}}`
		untypedIssuedXLM = `{"transfer":{"assetCode":"XLM","assetIssuer":"` + other + `"}}`
		untypedNoIssuer  = `{"transfer":{"assetCode":"XLM"}}`

		nestedUSDC       = `{"transfer":{"asset":{"issuedAsset":{"assetCode":"USDC","issuer":"` + circle + `"}}}}`
		nestedOtherUSDC  = `{"transfer":{"asset":{"issuedAsset":{"assetCode":"USDC","issuer":"` + other + `"}}}}`
		nestedNoIssuer   = `{"transfer":{"asset":{"issuedAsset":{"assetCode":"USDC"}}}}`
		nestedIssuedXLM  = `{"transfer":{"asset":{"issuedAsset":{"assetCode":"XLM","issuer":"` + other + `"}}}}`
		nestedNative     = `{"transfer":{"asset":{"native":true}}}`
		nestedNativeObj  = `{"transfer":{"asset":{"native":{}}}}`
		nestedNativeType = `{"transfer":{"asset":{"type":"native"}}}`
		nestedNotNative  = `{"transfer":{"asset":{"native":false}}}`

		fee = `{"fee":{"assetCode":"XLM","assetIssuer":"","assetType":"native"}}`
	)

	usdc := []string{"USDC"}
	tests := []struct {
		name   string
		codes  []string
		issuer string
		native bool
		event  string
		want   bool
	}{
		{name: "no flags passes everything", event: fee, want: true},

		{name: "flat code match", codes: usdc, event: flatUSDC, want: true},
		{name: "flat code mismatch", codes: []string{"AQUA"}, event: flatUSDC},
		{name: "flat second of several codes", codes: []string{"AQUA", "USDC"}, event: flatUSDC, want: true},
		{name: "flat code ignores issuer by default", codes: usdc, event: flatOtherUSDC, want: true},
		{name: "flat issuer match", codes: usdc, issuer: circle, event: flatUSDC, want: true},
		{name: "flat issuer mismatch", codes: usdc, issuer: circle, event: flatOtherUSDC},
		{name: "flat native has no issuer to match", codes: []string{"XLM"}, issuer: other, event: flatNative},

		{name: "flat native", native: true, event: flatNative, want: true},
		{name: "flat issued XLM is not native", native: true, event: flatIssuedXLM},
		{name: "flat issued asset is not native", native: true, event: flatUSDC},
		{name: "untyped flat native", native: true, event: untypedNative, want: true},
		{name: "untyped flat issued XLM is not native", native: true, event: untypedIssuedXLM},
		{name: "untyped flat XLM without issuer field is not native", native: true, event: untypedNoIssuer},
		{name: "native ignores code and issuer", codes: usdc, issuer: circle, native: true, event: flatNative, want: true},
		{name: "native with code does not match that code", codes: usdc, native: true, event: flatUSDC},

		{name: "nested code match", codes: usdc, event: nestedUSDC, want: true},
		{name: "nested code mismatch", codes: []string{"AQUA"}, event: nestedUSDC},
		{name: "nested issuer match", codes: usdc, issuer: circle, event: nestedUSDC, want: true},
		{name: "nested issuer mismatch", codes: usdc, issuer: circle, event: nestedOtherUSDC},
		{name: "nested issuer missing", codes: usdc, issuer: circle, event: nestedNoIssuer},
		{name: "nested native boolean", native: true, event: nestedNative, want: true},
		{name: "nested native object", native: true, event: nestedNativeObj, want: true},
		{name: "nested native type", native: true, event: nestedNativeType, want: true},
		{name: "nested native false", native: true, event: nestedNotNative},
		{name: "nested issued XLM is not native", native: true, event: nestedIssuedXLM},

		{name: "mint", codes: usdc, event: `{"mint":{"assetCode":"USDC"}}`, want: true},
		{name: "burn", codes: usdc, event: `{"burn":{"assetCode":"USDC"}}`, want: true},
		{name: "clawback", codes: usdc, event: `{"clawback":{"assetCode":"USDC"}}`, want: true},
		{name: "fee is always dropped", native: true, event: fee},
		{name: "payload without asset", codes: usdc, event: `{"transfer":{}}`},
	}

	t.Cleanup(func() { assetCodes, assetIssuer, nativeOnly = nil, "", false })
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assetCodes, assetIssuer, nativeOnly = tt.codes, tt.issuer, tt.native

			var event map[string]interface{}
			if err := json.Unmarshal([]byte(tt.event), &event); err != nil {
				t.Fatal(err)
			}
			if got := filterByAsset(event) != nil; got != tt.want {
				t.Fatalf("filterByAsset() kept event = %t, want %t: %s", got, tt.want, tt.event)
			}
		})
	}
}
