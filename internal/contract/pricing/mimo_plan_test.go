package pricing

import (
	"math"
	"testing"
	"time"
)

func TestMiMoPlanCreditsPricesTheThreeBuckets(t *testing.T) {
	noon := time.Date(2026, 12, 8, 12, 0, 0, 0, mimoPlanZone)
	u := UsageTokens{PromptTokens: 1_000_000, CacheHitTokens: 1_000_000, CacheMissTokens: 0, CompletionTokens: 1_000_000}
	got, ok := MiMoPlanCredits("mimo-v2.6-pro", u, noon)
	if !ok {
		t.Fatal("known model reported no plan rate")
	}
	if want := 2.5 + 600.0; math.Abs(got-want) > 1e-9 {
		t.Fatalf("credits = %v, want %v", got, want)
	}
}

func TestMiMoPlanCreditsBillsAnUnsplitPromptAsMisses(t *testing.T) {
	noon := time.Date(2026, 12, 8, 12, 0, 0, 0, mimoPlanZone)
	got, _ := MiMoPlanCredits("mimo-v2.6-flash", UsageTokens{PromptTokens: 2_000_000, CompletionTokens: 500_000}, noon)
	if want := 200.0 + 100.0; math.Abs(got-want) > 1e-9 {
		t.Fatalf("credits = %v, want %v", got, want)
	}
}

func TestMiMoPlanCreditsAppliesTheNightFactorOnlyBeforeEight(t *testing.T) {
	u := UsageTokens{PromptTokens: 1_000_000, CacheMissTokens: 1_000_000}
	cases := []struct {
		name string
		at   time.Time
		want float64
	}{
		{"midnight", time.Date(2026, 12, 8, 0, 0, 0, 0, mimoPlanZone), 240},
		{"last discounted minute", time.Date(2026, 12, 8, 7, 59, 0, 0, mimoPlanZone), 240},
		{"first full-price hour", time.Date(2026, 12, 8, 8, 0, 0, 0, mimoPlanZone), 300},
		{"utc 16:00 is beijing midnight", time.Date(2026, 12, 7, 16, 0, 0, 0, time.UTC), 240},
	}
	for _, tc := range cases {
		got, _ := MiMoPlanCredits("mimo-v2.6-pro", u, tc.at)
		if math.Abs(got-tc.want) > 1e-9 {
			t.Fatalf("%s: credits = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestMiMoPlanCreditsRefusesAnUnpublishedModel(t *testing.T) {
	if _, ok := MiMoPlanCredits("mimo-v2.5-pro", UsageTokens{PromptTokens: 1}, time.Now()); ok {
		t.Fatal("model without a published plan rate answered true")
	}
}
