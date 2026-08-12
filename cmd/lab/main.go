package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/rahulbhatia-rb/lago-solutions-engineering-billing-lab/internal/billing"
	"github.com/rahulbhatia-rb/lago-solutions-engineering-billing-lab/internal/debrief"
)

type Output struct {
	Scenario billing.Scenario `json:"scenario"`
	Invoice  billing.Invoice  `json:"invoice"`
	Debrief  debrief.Result   `json:"debrief"`
}

func main() {
	path := flag.String("scenario", "", "prospect billing scenario JSON")
	flag.Parse()
	if *path == "" { fmt.Fprintln(os.Stderr, "usage: lab -scenario <file>"); os.Exit(2) }
	b, err := os.ReadFile(*path); if err != nil { panic(err) }
	var s billing.Scenario; if err := json.Unmarshal(b, &s); err != nil { panic(err) }
	out, _ := json.MarshalIndent(Output{Scenario:s, Invoice:billing.Calculate(s), Debrief:debrief.Analyze(s)}, "", "  ")
	fmt.Println(string(out))
}
