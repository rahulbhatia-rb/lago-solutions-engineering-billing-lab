package billing

import "math"

type Scenario struct {
	Name                 string  `json:"name"`
	Currency             string  `json:"currency"`
	BaseFee              float64 `json:"base_fee"`
	IncludedUnits        float64 `json:"included_units"`
	UsageUnits           float64 `json:"usage_units"`
	PricePerBillingUnit  float64 `json:"price_per_billing_unit"`
	BillingUnitSize      float64 `json:"billing_unit_size"`
	MinimumCommitment    float64 `json:"minimum_commitment"`
	WebhookConfigured    bool    `json:"webhook_configured"`
	EventSchemaDefined   bool    `json:"event_schema_defined"`
	IdempotencySupported bool    `json:"idempotency_supported"`
	Aggregation          string  `json:"aggregation"`
}

type Invoice struct {
	BaseAmount    float64 `json:"base_amount"`
	BillableUnits float64 `json:"billable_units"`
	UsageAmount   float64 `json:"usage_amount"`
	Subtotal      float64 `json:"subtotal"`
	FinalAmount   float64 `json:"final_amount"`
	Currency      string  `json:"currency"`
}

func Calculate(s Scenario) Invoice {
	excess := math.Max(0, s.UsageUnits-s.IncludedUnits)
	billingUnits := 0.0
	if s.BillingUnitSize > 0 {
		billingUnits = math.Ceil(excess / s.BillingUnitSize)
	}
	usageAmount := billingUnits * s.PricePerBillingUnit
	subtotal := s.BaseFee + usageAmount
	final := math.Max(subtotal, s.MinimumCommitment)
	return Invoice{BaseAmount: s.BaseFee, BillableUnits: billingUnits, UsageAmount: usageAmount, Subtotal: subtotal, FinalAmount: final, Currency: s.Currency}
}
