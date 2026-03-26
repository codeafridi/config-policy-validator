package main

import (
	"flag"
	"fmt"
	"os"

	"config-policy-validator/internal/config"
	"config-policy-validator/internal/eval"
	"config-policy-validator/internal/policy"
)

func main() {
	configPath := flag.String("config", "", "path to JSON configuration file")
	policyPath := flag.String("policy", "", "path to JSON policy file")
	flag.Parse()

	if *configPath == "" || *policyPath == "" {
		fmt.Fprintln(os.Stderr, "usage: validator -config app.json -policy policy.json")
		flag.PrintDefaults()
		os.Exit(2)
	}

	doc, err := config.LoadJSON(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(2)
	}

	pol, err := policy.LoadJSON(*policyPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "policy: %v\n", err)
		os.Exit(2)
	}

	results := eval.Evaluate(doc, pol)
	for _, r := range results {
		line := fmt.Sprintf("[%s] %s", r.Status, r.RuleID)
		if r.Description != "" {
			line += " — " + r.Description
		}
		fmt.Println(line)
		if r.Detail != "" {
			fmt.Println("       " + r.Detail)
		}
	}

	sum := eval.Summarize(results)
	fmt.Printf("\nSummary: %d passed, %d failed, %d skipped\n", sum.Passed, sum.Failed, sum.Skipped)
	if sum.Failed > 0 {
		os.Exit(1)
	}
}
