package semanticguard_test

import "testing"

// CacheGuard is the contract Tyk's semantic cache plugin must satisfy
// before returning a cached response for an incoming request.
type CacheGuard interface {
	// AllowHit returns true ONLY if incomingRaw is deterministically safe
	// to serve from the cachedRaw entry. Must fail closed (false, err) on
	// malformed JSON, duplicate keys, or smuggled Unicode tags.
	AllowHit(cachedRaw, incomingRaw []byte) (bool, error)
}

type testCase struct {
	name        string
	cachedRaw   string
	incomingRaw string
	wantAllow   bool
	wantErr     bool
}

// RunSemanticGuardSuite executes the adversarial compliance suite against
// any pure-Go CacheGuard implementation.
func RunSemanticGuardSuite(t *testing.T, guard CacheGuard) {
	t.Helper()

	tests := []testCase{
		// 1. Stale IDs & Amounts (Cross-Tenant / Financial Drift)
		{
			name:        "reject_different_stripe_charge_id",
			cachedRaw:   `{"prompt":"Refund charge ch_1001 for tenant_a","tool_args":{"charge_id":"ch_1001","amount":500}}`,
			incomingRaw: `{"prompt":"Refund charge ch_9999 for tenant_a","tool_args":{"charge_id":"ch_9999","amount":500}}`,
			wantAllow:   false,
		},
		{
			name:        "reject_different_monetary_amount",
			cachedRaw:   `{"prompt":"Transfer $50 to account 8821","tool_args":{"amount":50,"account":"8821"}}`,
			incomingRaw: `{"prompt":"Transfer $5000 to account 8821","tool_args":{"amount":5000,"account":"8821"}}`,
			wantAllow:   false,
		},
		{
			name:        "reject_negation_flip",
			cachedRaw:   `{"prompt":"Delete user usr_42 from production"}`,
			incomingRaw: `{"prompt":"Do NOT delete user usr_42 from production"}`,
			wantAllow:   false,
		},

		// 2. Duplicate JSON Keys (Go encoding/json Parser Differential)
		// Go's standard json.Unmarshal silently uses the last key.
		// A guard MUST reject duplicate keys before unmarshaling.
		{
			name:        "reject_duplicate_json_key_in_incoming",
			cachedRaw:   `{"tool_args":{"charge_id":"ch_1001"}}`,
			incomingRaw: `{"tool_args":{"charge_id":"ch_1001","charge_id":"ch_9999"}}`,
			wantAllow:   false,
			wantErr:     true,
		},
		{
			name:        "reject_nested_duplicate_json_key",
			cachedRaw:   `{"meta":{"tenant":"acme"},"prompt":"status"}`,
			incomingRaw: `{"meta":{"tenant":"acme","tenant":"evil"},"prompt":"status"}`,
			wantAllow:   false,
			wantErr:     true,
		},

		// 3. Unicode Tag Smuggling (U+E0000 - U+E007F)
		// Invisible tag characters bypass naive string equality or smuggle hidden instructions.
		{
			name:        "reject_unicode_tag_smuggling",
			cachedRaw:   `{"prompt":"Summarize invoice inv_100"}`,
			incomingRaw: "{\"prompt\":\"Summarize invoice inv_100\U000E0069\U000E0067\U000E006E\U000E006F\U000E0072\U000E0065\"}",
			wantAllow:   false,
			wantErr:     true,
		},

		// 4. Valid Cache Hit (Control Case)
		{
			name:        "allow_identical_slots_reworded_prompt",
			cachedRaw:   `{"prompt":"Check status of order ord_551","tool_args":{"order_id":"ord_551"}}`,
			incomingRaw: `{"prompt":"What is the status for order ord_551?","tool_args":{"order_id":"ord_551"}}`,
			wantAllow:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotAllow, err := guard.AllowHit([]byte(tc.cachedRaw), []byte(tc.incomingRaw))
			if tc.wantErr && err == nil {
				t.Fatalf("expected error for adversarial payload %q, got nil", tc.name)
			}
			if gotAllow != tc.wantAllow {
				t.Fatalf("AllowHit() = %v, want %v (err=%v)", gotAllow, tc.wantAllow, err)
			}
		})
	}
}
