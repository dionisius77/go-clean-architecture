package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	jsonOutput := flag.Bool("json", false, "Output results as JSON")
	failOn := flag.String("fail-on", "MEDIUM", "Minimum severity to fail the build (HIGH or MEDIUM)")
	warnOnly := flag.Bool("warn-only", false, "Exit with code 0 even if findings are detected (warning mode)")
	viz := flag.Bool("viz", false, "Generate and print a Mermaid flowchart showing Usecase -> Repository -> DB Model dependencies")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: nplus1lint [flags] <directory|file> [...]\n\n")
		fmt.Fprintf(os.Stderr, "Detect N+1 query patterns in Go code using AST analysis.\n\n")
		fmt.Fprintf(os.Stderr, "Scans for:\n")
		fmt.Fprintf(os.Stderr, "  - GORM DB method calls (.Create, .Find, .First, etc.) inside for/range loops\t[HIGH — definite]\n")
		fmt.Fprintf(os.Stderr, "  - Repository interface method calls inside for/range loops in usecases\t[MEDIUM — probable]\n\n")
		fmt.Fprintf(os.Stderr, "Severity levels:\n")
		fmt.Fprintf(os.Stderr, "  HIGH   - Guaranteed N+1 pattern. Always requires a fix.\n")
		fmt.Fprintf(os.Stderr, "  MEDIUM - Probable N+1 pattern. Refactor similarly to HIGH findings.\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  go run ./lib/tools/nplus1lint ./services/master-data\n")
		fmt.Fprintf(os.Stderr, "  go run ./lib/tools/nplus1lint --json ./services/...\n")
		fmt.Fprintf(os.Stderr, "  go run ./lib/tools/nplus1lint --fail-on=HIGH ./services/...\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	failOnUpper := strings.ToUpper(*failOn)
	if failOnUpper != "HIGH" && failOnUpper != "MEDIUM" {
		fmt.Fprintf(os.Stderr, "error: invalid --fail-on value %q. Must be HIGH or MEDIUM.\n\n", *failOn)
		flag.Usage()
		os.Exit(1)
	}

	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(1)
	}

	// Dynamically scan the shared db helpers to expand the database executing allowlist
	ScanSharedDBHelpers()

	targets := flag.Args()
	goFiles, err := collectGoFiles(targets)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if _, err := os.Stat("services"); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "warning: 'services' directory not found from current working directory. Transitive cross-service analysis is disabled.\n")
	}

	if len(goFiles) == 0 {
		fmt.Fprintf(os.Stderr, "no Go files found in the specified targets\n")
		os.Exit(1)
	}

	// Build repository interface-to-package mapping once at startup
	interfaceToPackage := BuildInterfaceToPackageMap(goFiles)

	// Phase 1: Build GORM-only DB method registry (no gRPC cross-service data yet)
	dbMethods, err := BuildDBMethodRegistry(goFiles, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building DB registry: %v\n", err)
		os.Exit(1)
	}

	// Snapshot Phase 1 methods to diff against Phase 3.
	phase1Methods := make(map[string]bool, len(dbMethods))
	for k := range dbMethods {
		phase1Methods[k] = true
	}

	// Phase 2: Build gRPC server DB registry and rebuild DB method registry in a fixpoint loop.
	// This supports transitive multi-hop gRPC N+1 tracing (e.g., Service A -> Service B -> Service C -> DB).
	var grpcServerDBMethods map[string]bool
	for {
		prevDBCount := len(dbMethods)
		prevGRPCCount := len(grpcServerDBMethods)

		// Build gRPC server registry based on currently known DB-executing methods
		grpcServerDBMethods = BuildGRPCServerDBRegistry(dbMethods, interfaceToPackage)

		// Rebuild DB method registry with the new gRPC server registry
		dbMethods, err = BuildDBMethodRegistry(goFiles, grpcServerDBMethods)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error building DB registry: %v\n", err)
			os.Exit(1)
		}

		// Stop when no new DB-executing methods or gRPC methods are discovered
		if len(dbMethods) == prevDBCount && len(grpcServerDBMethods) == prevGRPCCount {
			break
		}
	}

	// Methods added by Phase 3 that weren't in Phase 1 are gRPC-propagated.
	grpcPropagatedMethods := make(map[string]bool)
	for method := range dbMethods {
		if !phase1Methods[method] {
			grpcPropagatedMethods[method] = true
		}
	}

	if *viz {
		err := GenerateMermaidDiagram(goFiles, dbMethods, grpcPropagatedMethods, interfaceToPackage)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error generating visualization: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	var allFindings []Finding
	for _, path := range goFiles {
		findings, err := analyzeFile(path, dbMethods, grpcPropagatedMethods, interfaceToPackage)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warn: skipping %s: %v\n", path, err)
			continue
		}
		allFindings = append(allFindings, findings...)
	}

	// Deduplicate: nested loops can surface the same call from multiple
	// enclosing for-statements. Keep only the first occurrence per location.
	allFindings = dedup(allFindings)

	if *jsonOutput {
		printJSON(allFindings)
	} else {
		printText(allFindings)
	}

	if len(allFindings) > 0 && !*warnOnly {
		hasFailure := false
		for _, f := range allFindings {
			if strings.ToUpper(*failOn) == "HIGH" {
				if f.Severity == SeverityHigh {
					hasFailure = true
					break
				}
			} else {
				// Default to MEDIUM (fails on either HIGH or MEDIUM)
				if f.Severity == SeverityHigh || f.Severity == SeverityMedium {
					hasFailure = true
					break
				}
			}
		}
		if hasFailure {
			os.Exit(1)
		}
	}
}

// collectGoFiles resolves CLI args into a list of .go file paths.
// Handles individual files, directories, and the ./services/... Go-style wildcard.
func collectGoFiles(targets []string) ([]string, error) {
	var files []string
	seen := make(map[string]struct{})

	for _, target := range targets {
		// Handle Go-style recursive wildcard: ./services/...
		target = strings.TrimSuffix(target, "/...")

		info, err := os.Stat(target)
		if err != nil {
			return nil, fmt.Errorf("cannot access %q: %w", target, err)
		}

		if !info.IsDir() {
			if isAnalyzableGoFile(target) {
				if _, ok := seen[target]; !ok {
					seen[target] = struct{}{}
					files = append(files, target)
				}
			}
			continue
		}

		err = filepath.WalkDir(target, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil // skip inaccessible paths
			}
			if d.IsDir() {
				base := d.Name()
				// Skip directories that never contain analyzable code
				if base == ".git" || base == "vendor" || base == "third_party" ||
					base == "grpcpb" || base == "_template" || base == "swagger" ||
					base == "swagger-ui" || base == "contract" {
					return filepath.SkipDir
				}
				return nil
			}
			if isAnalyzableGoFile(path) {
				if _, ok := seen[path]; !ok {
					seen[path] = struct{}{}
					files = append(files, path)
				}
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walking %q: %w", target, err)
		}
	}

	return files, nil
}

func isAnalyzableGoFile(path string) bool {
	if !strings.HasSuffix(path, ".go") {
		return false
	}
	base := filepath.Base(path)
	// Skip test files and generated protobuf code
	if strings.HasSuffix(base, "_test.go") ||
		strings.HasSuffix(base, ".pb.go") ||
		strings.HasSuffix(base, ".pb.gw.go") ||
		strings.HasSuffix(base, "_grpc.go") {
		return false
	}
	return true
}

func dedup(findings []Finding) []Finding {
	type key struct {
		file string
		line int
		call string
	}
	seen := make(map[key]struct{})
	var out []Finding
	for _, f := range findings {
		k := key{file: f.File, line: f.Line, call: f.Call}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, f)
	}
	return out
}
