// mimo_plan.go — Token Plan quota, measured in Credits rather than currency.
package pricing

import "time"

// mimoPlanRate is one model's plan cost per 1M tokens.
type mimoPlanRate struct {
	CacheHit float64
	Input    float64
	Output   float64
}

// Published 2026-12; plan Credits are a quota unit, so they never enter officialRates.
var mimoPlanRates = map[string]mimoPlanRate{
	"mimo-v2.6-pro":            {CacheHit: 2.5, Input: 300, Output: 600},
	"mimo-v2.6-flash":          {CacheHit: 2, Input: 100, Output: 200},
	"mimo-v2.6-pro-ultraspeed": {CacheHit: 25, Input: 3000, Output: 6000},
}

const mimoNightFactor = 0.8

var mimoPlanZone = time.FixedZone("UTC+8", 8*60*60)

// MiMoPlanCredits reports what one request drew from a Token Plan quota.
// Unknown models answer false so no caller prints a number nobody published.
func MiMoPlanCredits(model string, u UsageTokens, at time.Time) (float64, bool) {
	rate, ok := mimoPlanRates[model]
	if !ok {
		return 0, false
	}
	hit, miss, _ := u.CacheSplit()
	credits := float64(hit)/1e6*rate.CacheHit +
		float64(miss)/1e6*rate.Input +
		float64(u.CompletionTokens)/1e6*rate.Output
	// The vendor discounts 00:00–08:00 Beijing time (UTC 16:00–24:00).
	if at.In(mimoPlanZone).Hour() < 8 {
		credits *= mimoNightFactor
	}
	return credits, true
}
