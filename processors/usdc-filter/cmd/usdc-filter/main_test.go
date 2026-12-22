package main

import "testing"

func TestFilterUSDC(t *testing.T) {
	tests := []struct {
		name  string
		event map[string]interface{}
		want  bool
	}{
		{
			name: "Circle mainnet USDC passes",
			event: map[string]interface{}{
				"transfer": map[string]interface{}{"assetCode": "USDC", "assetIssuer": "GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN"},
			},
			want: true,
		},
		{
			name: "Circle testnet USDC passes",
			event: map[string]interface{}{
				"transfer": map[string]interface{}{"assetCode": "USDC", "assetIssuer": "GBBD47IF6LWK7P7MDEVSCWR7DPUWV3NY3DTQEVFL4NAT4AQH3ZLLFLA5"},
			},
			want: true,
		},
		{
			name: "USDC from another issuer is dropped",
			event: map[string]interface{}{
				"transfer": map[string]interface{}{"assetCode": "USDC", "assetIssuer": "GDQPT65VSMG7PRBUV2GHPANXGNMOAHMUSDMNIIWE5QIVERCOX36WFYXS"},
			},
		},
		{
			name: "USDC without an issuer is dropped",
			event: map[string]interface{}{
				"transfer": map[string]interface{}{"assetCode": "USDC"},
			},
		},
		{
			name: "other code from a Circle issuer is dropped",
			event: map[string]interface{}{
				"transfer": map[string]interface{}{"assetCode": "EURC", "assetIssuer": "GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN"},
			},
		},
		{
			name: "other asset is dropped",
			event: map[string]interface{}{
				"transfer": map[string]interface{}{"assetCode": "XLM"},
			},
		},
		{
			name: "non-transfer event is dropped",
			event: map[string]interface{}{
				"fee": map[string]interface{}{"assetCode": "USDC"},
			},
		},
		{
			name: "missing asset code is dropped",
			event: map[string]interface{}{
				"transfer": map[string]interface{}{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterUSDC(tt.event)
			if (got != nil) != tt.want {
				t.Fatalf("filterUSDC() returned event = %t, want %t", got != nil, tt.want)
			}
		})
	}
}
