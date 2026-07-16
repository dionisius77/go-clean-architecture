package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const (
	colorReset   = "\033[0m"
	colorRed     = "\033[1;31m"
	colorYellow  = "\033[1;33m"
	colorGreen   = "\033[1;32m"
	colorCyan    = "\033[1;36m"
	colorMagenta = "\033[1;35m"
)

func printText(findings []Finding) {
	if len(findings) == 0 {
		fmt.Printf("%sNo N+1 patterns detected.%s\n", colorGreen, colorReset)
		return
	}

	// Group by file for cleaner output.
	grouped := make(map[string][]Finding)
	var order []string
	for _, f := range findings {
		if _, exists := grouped[f.File]; !exists {
			order = append(order, f.File)
		}
		grouped[f.File] = append(grouped[f.File], f)
	}

	highCount := 0
	medCount := 0
	crossSvcCount := 0
	for _, f := range findings {
		if f.Severity == SeverityHigh {
			highCount++
		} else {
			medCount++
		}
		if f.Source == SourceCrossService {
			crossSvcCount++
		}
	}

	summary := fmt.Sprintf(
		"%sFound %d potential N+1 pattern(s)  —  %s%d HIGH (definite)%s, %s%d MEDIUM (probable)%s",
		colorRed, len(findings),
		colorRed, highCount, colorReset,
		colorYellow, medCount, colorReset,
	)
	if crossSvcCount > 0 {
		summary += fmt.Sprintf(", %s%d cross-service%s", colorMagenta, crossSvcCount, colorReset)
	}
	fmt.Println(summary)
	fmt.Println(strings.Repeat("─", 72))

	for _, file := range order {
		ff := grouped[file]
		fmt.Printf("\n%s%s%s\n", colorCyan, file, colorReset)
		for _, f := range ff {
			var severity, confidence string
			if f.Severity == SeverityHigh {
				severity = colorRed + "HIGH" + colorReset
				confidence = colorRed + "definite" + colorReset
			} else {
				severity = colorYellow + "MEDIUM" + colorReset
				confidence = colorYellow + "probable" + colorReset
			}
			sourceTag := ""
			if f.Source == SourceCrossService {
				sourceTag = " · " + colorMagenta + "cross-service" + colorReset
			}
			fmt.Printf("  L%-4d [%s · %s%s] %s\n", f.Line, severity, confidence, sourceTag, f.FuncName)
			fmt.Printf("         call: %s\n", f.Call)
			fmt.Printf("         %s\n", f.Reason)
		}
	}

	fmt.Println()
	fmt.Println(strings.Repeat("─", 72))
	totalSummary := fmt.Sprintf(
		"Total: %d finding(s)  —  %s%d HIGH (definite)%s, %s%d MEDIUM (probable)%s",
		len(findings),
		colorRed, highCount, colorReset,
		colorYellow, medCount, colorReset,
	)
	if crossSvcCount > 0 {
		totalSummary += fmt.Sprintf(", %s%d cross-service%s", colorMagenta, crossSvcCount, colorReset)
	}
	fmt.Println(totalSummary)
	fmt.Println()
	fmt.Println("Triage guide:")
	fmt.Printf("  %sHIGH%s    → Guaranteed N+1. Refactor immediately.\n", colorRed, colorReset)
	fmt.Printf("           %s💡%s move this GORM call outside the loop — collect all identifiers and use WHERE IN (…) or pass a slice to Create/Save\n", colorCyan, colorReset)
	fmt.Printf("  %sMEDIUM%s  → Probable N+1. Refactor similarly to HIGH findings.\n", colorYellow, colorReset)
	fmt.Printf("           %s💡%s collect all identifiers upfront and call this method once outside the loop, or switch to a batch variant (e.g., FindByIDs) if available\n", colorCyan, colorReset)
	if crossSvcCount > 0 {
		fmt.Printf("  %sCROSS%s   → N+1 across gRPC service boundary. The underlying call hits another service's database.\n", colorMagenta, colorReset)
		fmt.Printf("           %s💡%s replace per-item gRPC calls with a batch endpoint (e.g., GetByIDs) called once outside the loop\n", colorCyan, colorReset)
	}
	fmt.Println()
	fmt.Println("Suppress false positives with: //nolint:nplus1")
}

func printJSON(findings []Finding) {
	if findings == nil {
		findings = []Finding{}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(findings)
}
