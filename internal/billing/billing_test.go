package billing

import "testing"

func TestHybridPricing(t *testing.T) {
	s := Scenario{BaseFee: 2000, IncludedUnits: 10000000, UsageUnits: 12500000, PricePerBillingUnit: 0.15, BillingUnitSize: 1000}
	got := Calculate(s)
	if got.FinalAmount != 2375 { t.Fatalf("expected 2375, got %v", got.FinalAmount) }
}

func TestMinimumCommitment(t *testing.T) {
	s := Scenario{BaseFee: 500, IncludedUnits: 0, UsageUnits: 100, PricePerBillingUnit: 1, BillingUnitSize: 1, MinimumCommitment: 1000}
	got := Calculate(s)
	if got.FinalAmount != 1000 { t.Fatalf("expected minimum commitment, got %v", got.FinalAmount) }
}
