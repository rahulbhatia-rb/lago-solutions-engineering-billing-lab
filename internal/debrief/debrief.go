package debrief

import "github.com/rahulbhatia-rb/lago-solutions-engineering-billing-lab/internal/billing"

type Result struct {
	ReadyForPOC bool     `json:"ready_for_poc"`
	Risks       []string `json:"risks,omitempty"`
	Questions   []string `json:"questions,omitempty"`
	NextActions []string `json:"next_actions,omitempty"`
}

func Analyze(s billing.Scenario) Result {
	var risks, questions, next []string
	if !s.EventSchemaDefined {
		risks = append(risks, "usage event schema is not yet defined")
		next = append(next, "define event properties and customer mapping")
	}
	if !s.IdempotencySupported {
		risks = append(risks, "usage ingestion replay/duplication risk")
		next = append(next, "agree idempotency strategy for usage events")
	}
	if !s.WebhookConfigured {
		questions = append(questions, "which invoice/payment lifecycle events must reach downstream systems?")
		next = append(next, "configure and test webhook delivery")
	}
	if s.Aggregation == "" {
		questions = append(questions, "what aggregation semantics should apply to the billable metric?")
	}
	questions = append(questions,
		"what is the source of truth for customer/account IDs?",
		"how should corrections or late-arriving events be handled?",
		"what needs to be demonstrated to engineering vs finance stakeholders?",
	)
	return Result{ReadyForPOC: len(risks) == 0, Risks: risks, Questions: questions, NextActions: next}
}
