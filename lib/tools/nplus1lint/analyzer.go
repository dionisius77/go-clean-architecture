package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// Severity indicates how likely a finding is to be a real N+1.
type Severity string

const (
	SeverityHigh   Severity = "HIGH"   // Direct GORM DB call inside loop
	SeverityMedium Severity = "MEDIUM" // Repository interface call inside loop
)

// Source indicates the origin of the detected N+1 pattern.
type Source string

const (
	SourceGORM         Source = "GORM"          // Direct GORM DB call
	SourceRepository   Source = "REPOSITORY"    // Repository interface call (local DB)
	SourceCrossService Source = "CROSS_SERVICE" // gRPC cross-service call that hits DB
)

// Finding represents a single detected N+1 pattern.
type Finding struct {
	File       string   `json:"file"`
	Line       int      `json:"line"`
	FuncName   string   `json:"func"`
	Call       string   `json:"call"`
	Severity   Severity `json:"severity"`
	Source     Source   `json:"source"`
	Reason     string   `json:"reason"`
	Suggestion string   `json:"suggestion,omitempty"`
}

// GORM methods that hit the database. Both reads and writes.
var gormDBMethods = map[string]bool{
	"Create":  true,
	"Save":    true,
	"Updates": true,
	"Update":  true,
	"Delete":  true,
	"Exec":    true,
	"Raw":     true,
	"First":   true,
	"Find":    true,
	"Take":    true,
	"Last":    true,
	"Pluck":   true,
	"Count":   true,
	"Scan":    true,
	"Row":     true,
	"Rows":    true,
}

// GORM methods that only build queries but don't execute them.
// These are safe on their own — only dangerous when chained with an executing method.
var gormBuilderMethods = map[string]bool{
	"Where":    true,
	"Or":       true,
	"Not":      true,
	"Select":   true,
	"Omit":     true,
	"Joins":    true,
	"Group":    true,
	"Having":   true,
	"Order":    true,
	"Limit":    true,
	"Offset":   true,
	"Preload":  true,
	"Scopes":   true,
	"Clauses":  true,
	"Assign":   true,
	"Attrs":    true,
	"Model":    true,
	"Table":    true,
	"Session":  true,
	"Debug":    true,
	"Set":      true,
	"Get":      true,
	"Unscoped": true,
}

// BuildDBMethodRegistry scans Go files that represent repository implementations,
// extracts all methods defined on structs, and determines which ones execute
// database calls (either directly via GORM or transitively via gRPC → another service → DB).
// grpcServerDBMethods, when non-nil, provides a mapping of gRPC method names
// that are known to execute database queries on the server side.
func BuildDBMethodRegistry(files []string, grpcServerDBMethods map[string]bool) (map[string]bool, error) {
	dbExecuting := make(map[string]bool)

	var methods []*repoMethod

	// Collect repository files to scan. We always walk "services" to build
	// a complete registry, but fallback to targeted CLI files if "services" directory
	// cannot be walked.
	var repoFiles []string
	_ = filepath.WalkDir("services", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			base := d.Name()
			if base == ".git" || base == "vendor" || base == "third_party" ||
				base == "grpcpb" || base == "_template" || base == "contract" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			if strings.Contains(path, "/repository/") && !strings.Contains(path, "/app/repository/") {
				repoFiles = append(repoFiles, path)
			}
		}
		return nil
	})

	// Fallback to the CLI-passed files list if we couldn't find any in "services"
	if len(repoFiles) == 0 {
		for _, path := range files {
			if strings.Contains(path, "/repository/") && !strings.Contains(path, "/app/repository/") {
				repoFiles = append(repoFiles, path)
			}
		}
	}

	for _, path := range repoFiles {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			continue
		}

		packageName := f.Name.Name
		grpcClientFields := collectGRPCClientFields(f)

		visitor := &registryVisitor{
			packageName:         packageName,
			methods:             &methods,
			dbExecuting:         dbExecuting,
			grpcClientFields:    grpcClientFields,
			grpcServerDBMethods: grpcServerDBMethods,
		}
		ast.Walk(visitor, f)
	}

	// Propagate transitively
	for {
		changed := false
		for _, m := range methods {
			if m.isDB {
				continue
			}
			for _, called := range m.calls {
				if dbExecuting[called] {
					m.isDB = true
					dbExecuting[m.name] = true
					changed = true
					break
				}
			}
		}
		if !changed {
			break
		}
	}

	return dbExecuting, nil
}

type usecaseMethod struct {
	name  string
	calls []string
	isDB  bool
}

// BuildGRPCServerDBRegistry analyzes usecase implementation files across all services
// to determine which methods (by name) ultimately execute database queries on the server side.
// It cross-references: usecase method → calls repository method → is that method in dbMethods?
// It runs a fixpoint loop to propagate DB-executing status transitively for internal usecase helper calls.
func BuildGRPCServerDBRegistry(dbMethods map[string]bool, interfaceToPackage map[string]string) map[string]bool {
	grpcDBMethods := make(map[string]bool)
	var methods []*usecaseMethod

	_ = filepath.WalkDir("services", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			base := d.Name()
			if base == ".git" || base == "vendor" || base == "third_party" ||
				base == "grpcpb" || base == "_template" || base == "contract" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if !strings.Contains(path, "/app/usecase/") {
			return nil
		}

		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil
		}

		repoFields := collectPackageRepoFields(path)

		ast.Inspect(f, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Body == nil {
				return true
			}

			methodName := fn.Name.Name
			currentMethod := &usecaseMethod{name: methodName}
			methods = append(methods, currentMethod)

			ast.Inspect(fn.Body, func(inner ast.Node) bool {
				call, ok := inner.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					// Handle direct function calls (non-method helper functions)
					if ident, ok := call.Fun.(*ast.Ident); ok {
						currentMethod.calls = append(currentMethod.calls, ident.Name)
					}
					return true
				}
				receiverName := resolveReceiverFieldName(sel)
				if receiverName != "" {
					if interfaceName, isRepo := repoFields[receiverName]; isRepo {
						pkgName := getPackageName(interfaceName, interfaceToPackage)
						qualifiedMethod := pkgName + "." + sel.Sel.Name
						if dbMethods[qualifiedMethod] {
							currentMethod.isDB = true
							grpcDBMethods[methodName] = true
						}
					}
				} else if receiverName == "uc" || receiverName == "h" {
					// Method call on the same usecase receiver (internal helper method call)
					currentMethod.calls = append(currentMethod.calls, sel.Sel.Name)
				}
				return true
			})

			return true
		})

		return nil
	})

	// Run fixpoint loop to propagate transitive usecase DB-executing methods
	for {
		changed := false
		for _, m := range methods {
			if m.isDB {
				continue
			}
			for _, called := range m.calls {
				if grpcDBMethods[called] {
					m.isDB = true
					grpcDBMethods[m.name] = true
					changed = true
					break
				}
			}
		}
		if !changed {
			break
		}
	}

	return grpcDBMethods
}

type registryVisitor struct {
	packageName         string
	currentMethod       *repoMethod
	methods             *[]*repoMethod
	dbExecuting         map[string]bool
	grpcClientFields    map[string]bool
	grpcServerDBMethods map[string]bool
}

type repoMethod struct {
	name  string
	calls []string
	isDB  bool
}

func (v *registryVisitor) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return nil
	}

	switch n := node.(type) {
	case *ast.FuncDecl:
		if n.Recv != nil && n.Body != nil {
			qualifiedName := v.packageName + "." + n.Name.Name
			newMethod := &repoMethod{name: qualifiedName}
			*v.methods = append(*v.methods, newMethod)
			methodVisitor := *v
			methodVisitor.currentMethod = newMethod
			return &methodVisitor
		}
		return nil // Skip functions without receivers

	case *ast.CallExpr:
		if v.currentMethod != nil {
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
				callMethod := sel.Sel.Name
				if gormDBMethods[callMethod] {
					v.currentMethod.isDB = true
					v.dbExecuting[v.currentMethod.name] = true
				} else if v.grpcServerDBMethods != nil && v.grpcServerDBMethods[callMethod] {
					receiverName := resolveReceiverFieldName(sel)
					if receiverName != "" && v.grpcClientFields[receiverName] {
						v.currentMethod.isDB = true
						v.dbExecuting[v.currentMethod.name] = true
					}
				} else {
					v.currentMethod.calls = append(v.currentMethod.calls, v.packageName+"."+callMethod)
				}
			}
		}
	}
	return v
}

// analyzeFile parses a single Go file and returns all N+1 findings.
func analyzeFile(path string, dbMethods map[string]bool, grpcMethods map[string]bool, interfaceToPackage map[string]string) ([]Finding, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	// Collect nolint comment positions for suppression.
	nolintLines := collectNolintLines(fset, f)

	// Identify struct fields whose type names end in "Repository" or "Repo".
	// These are the receiver names we flag at MEDIUM severity in usecases.
	repoFields := collectPackageRepoFields(path)

	var findings []Finding

	visitor := &linterVisitor{
		fset:               fset,
		filePath:           path,
		repoFields:         repoFields,
		nolintLines:        nolintLines,
		findings:           &findings,
		dbMethods:          dbMethods,
		grpcMethods:        grpcMethods,
		interfaceToPackage: interfaceToPackage,
	}

	ast.Walk(visitor, f)

	return findings, nil
}

type linterVisitor struct {
	fset               *token.FileSet
	filePath           string
	funcName           string
	loopDepth          int
	repoFields         map[string]string
	nolintLines        map[int]bool
	findings           *[]Finding
	dbMethods          map[string]bool
	grpcMethods        map[string]bool
	interfaceToPackage map[string]string
}

func (v *linterVisitor) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return nil
	}

	switch n := node.(type) {
	case *ast.FuncDecl:
		// Reset state for each function declaration.
		fnVisitor := *v
		fnVisitor.funcName = n.Name.Name
		fnVisitor.loopDepth = 0
		return &fnVisitor

	case *ast.ForStmt, *ast.RangeStmt:
		if rangeStmt, ok := n.(*ast.RangeStmt); ok {
			if isConstantBoundedRange(rangeStmt.X) {
				return nil
			}
		} else if forStmt, ok := n.(*ast.ForStmt); ok {
			if isConstantBoundedFor(forStmt) {
				return nil
			}
		}
		// Increment loop depth inside loops.
		loopVisitor := *v
		loopVisitor.loopDepth++
		return &loopVisitor

	case *ast.CallExpr:
		if v.loopDepth > 0 {
			v.checkCall(n)
		}
	}

	return v
}

func (v *linterVisitor) checkCall(call *ast.CallExpr) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}

	methodName := sel.Sel.Name
	line := v.fset.Position(call.Pos()).Line

	// Check for nolint suppression.
	if v.nolintLines[line] {
		return
	}

	// --- Pattern 1: Direct GORM DB method call ---
	// Matches: db.Create(...), r.db.WithContext(ctx).Find(...), tx.Exec(...), etc.
	if gormDBMethods[methodName] {
		callStr := selectorChainString(sel)
		*v.findings = append(*v.findings, Finding{
			File:       v.filePath,
			Line:       line,
			FuncName:   v.funcName,
			Call:       callStr + "(" + argsPreview(call) + ")",
			Severity:   SeverityHigh,
			Source:     SourceGORM,
			Reason:     "direct GORM ." + methodName + "() call inside a for loop — guaranteed N+1: each iteration executes a separate database round-trip",
			Suggestion: "move this GORM call outside the loop — collect all identifiers and use WHERE IN (…) or pass a slice to Create/Save",
		})
		return
	}

	receiverName := resolveReceiverFieldName(sel)
	if receiverName != "" {
		if interfaceName, isRepo := v.repoFields[receiverName]; isRepo {
			pkgName := getPackageName(interfaceName, v.interfaceToPackage)
			qualifiedMethod := pkgName + "." + methodName

			if !v.dbMethods[qualifiedMethod] {
				return
			}
			callStr := selectorChainString(sel)

			source := SourceRepository
			reason := "call to ." + methodName + "() via repository interface inside a for loop — likely N+1 (method was detected as executing GORM DB queries)"
			suggestion := "collect all identifiers upfront and call this method once outside the loop, or switch to a batch variant (e.g., FindByIDs) if available"
			if v.grpcMethods[qualifiedMethod] {
				source = SourceCrossService
				reason = "call to ." + methodName + "() via repository interface inside a for loop — cross-service N+1: method calls a gRPC service that executes database queries"
				suggestion = "collect all identifiers upfront and call the batch gRPC endpoint (e.g., GetByIDs) once outside the loop instead of per-item calls"
			}

			*v.findings = append(*v.findings, Finding{
				File:       v.filePath,
				Line:       line,
				FuncName:   v.funcName,
				Call:       callStr + "(" + argsPreview(call) + ")",
				Severity:   SeverityMedium,
				Source:     source,
				Reason:     reason,
				Suggestion: suggestion,
			})
		}
	}
}

// collectRepoFields scans all struct type declarations in the file and returns
// a mapping of field names whose type name contains "Repository" (case-sensitive) to their interface type.
func collectRepoFields(f *ast.File) map[string]string {
	fields := make(map[string]string)

	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return true
		}
		for _, field := range st.Fields.List {
			typeName := typeNameString(field.Type)
			cleanName := typeName
			if idx := strings.Index(cleanName, "."); idx != -1 {
				cleanName = cleanName[idx+1:]
			}
			if strings.Contains(cleanName, "Repository") || strings.Contains(cleanName, "Repo") {
				for _, name := range field.Names {
					fields[name.Name] = cleanName
				}
			}
		}
		return true
	})

	return fields
}

// collectGRPCClientFields scans all struct type declarations in the file and returns
// a set of field names whose type name ends with "Client" (case-sensitive).
// This identifies fields like: vtCli pb.VehicleTypeServiceV1Client
func collectGRPCClientFields(f *ast.File) map[string]bool {
	fields := make(map[string]bool)

	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return true
		}
		for _, field := range st.Fields.List {
			typeName := typeNameString(field.Type)
			if strings.HasSuffix(typeName, "Client") {
				for _, name := range field.Names {
					fields[name.Name] = true
				}
			}
		}
		return true
	})

	return fields
}

// collectNolintLines returns line numbers that have a //nolint:nplus1 comment.
func collectNolintLines(fset *token.FileSet, f *ast.File) map[int]bool {
	lines := make(map[int]bool)
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if strings.Contains(c.Text, "nolint:nplus1") {
				lines[fset.Position(c.Pos()).Line] = true
			}
		}
	}
	return lines
}

// selectorChainString reconstructs a.b.c from nested SelectorExpr nodes.
func selectorChainString(sel *ast.SelectorExpr) string {
	parts := []string{sel.Sel.Name}
	x := sel.X
	for {
		switch v := x.(type) {
		case *ast.SelectorExpr:
			parts = append([]string{v.Sel.Name}, parts...)
			x = v.X
		case *ast.Ident:
			parts = append([]string{v.Name}, parts...)
			return strings.Join(parts, ".")
		case *ast.CallExpr:
			// Handle chained calls like db.WithContext(ctx).Create(...)
			if innerSel, ok := v.Fun.(*ast.SelectorExpr); ok {
				parts = append([]string{innerSel.Sel.Name + "(…)"}, parts...)
				x = innerSel.X
			} else {
				return strings.Join(parts, ".")
			}
		default:
			return strings.Join(parts, ".")
		}
	}
}

// resolveReceiverFieldName extracts the field name from patterns like:
//
//	uc.someRepo.Method()  → "someRepo"
//	r.db.Method()         → "db"
//
// Returns the penultimate identifier in the selector chain.
func resolveReceiverFieldName(sel *ast.SelectorExpr) string {
	// sel is X.Method — we want the name of X if X is a.b (return "b")
	switch x := sel.X.(type) {
	case *ast.SelectorExpr:
		return x.Sel.Name
	case *ast.Ident:
		return x.Name
	case *ast.CallExpr:
		// Chained: something.Call().Method() — resolve the inner call's receiver
		if innerSel, ok := x.Fun.(*ast.SelectorExpr); ok {
			return resolveReceiverFieldName(innerSel)
		}
	}
	return ""
}

// typeNameString extracts a string representation of a type expression.
func typeNameString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return typeNameString(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return typeNameString(t.X)
	case *ast.InterfaceType:
		return "interface{}"
	default:
		return ""
	}
}

// argsPreview returns a short preview of call arguments for display.
func argsPreview(call *ast.CallExpr) string {
	if len(call.Args) == 0 {
		return ""
	}

	argsToRender := call.Args
	truncate := false
	if len(call.Args) > 3 {
		argsToRender = call.Args[:2]
		truncate = true
	}

	var parts []string
	for _, arg := range argsToRender {
		switch v := arg.(type) {
		case *ast.Ident:
			parts = append(parts, v.Name)
		case *ast.SelectorExpr:
			parts = append(parts, selectorChainString(v))
		case *ast.UnaryExpr:
			if ident, ok := v.X.(*ast.Ident); ok {
				parts = append(parts, "&"+ident.Name)
			} else {
				parts = append(parts, "…")
			}
		case *ast.BasicLit:
			s := v.Value
			if len(s) > 20 {
				s = s[:17] + "..."
			}
			parts = append(parts, s)
		default:
			parts = append(parts, "…")
		}
	}
	if truncate {
		parts = append(parts, "…")
	}
	return strings.Join(parts, ", ")
}

func isConstantBoundedRange(expr ast.Expr) bool {
	cl, ok := expr.(*ast.CompositeLit)
	if !ok {
		return false
	}
	switch cl.Type.(type) {
	case *ast.ArrayType, *ast.MapType:
		// Safe constant bounds, e.g. []string{"a", "b"} or map[string]int{"a": 1} with <= 3 items.
		return len(cl.Elts) <= 3
	}
	return false
}

func isConstantBoundedFor(n *ast.ForStmt) bool {
	if n.Cond == nil {
		return false
	}
	bin, ok := n.Cond.(*ast.BinaryExpr)
	if !ok {
		return false
	}
	// Check if condition is < or <=
	if bin.Op != token.LSS && bin.Op != token.LEQ {
		return false
	}
	// Check if Y is a literal integer <= 3
	lit, ok := bin.Y.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return false
	}
	var val int
	_, err := fmt.Sscan(lit.Value, &val)
	if err != nil {
		return false
	}
	return val <= 3
}

func collectPackageRepoFields(filePath string) map[string]string {
	fields := make(map[string]string)
	dir := filepath.Dir(filePath)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fields
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			continue
		}
		for k, v := range collectRepoFields(f) {
			fields[k] = v
		}
	}
	return fields
}

// BuildInterfaceToPackageMap scans all repository implementation constructors
// to build a mapping from interface names to their implementing package name.
func BuildInterfaceToPackageMap(files []string) map[string]string {
	interfaceToPackage := make(map[string]string)
	for _, path := range files {
		if !strings.Contains(path, "/repository/") || strings.Contains(path, "/app/repository/") {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			continue
		}
		packageName := f.Name.Name
		ast.Inspect(f, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if ok && fn.Recv == nil {
				intfName := extractInterfaceFromConstructor(fn)
				if intfName != "" {
					interfaceToPackage[intfName] = packageName
				}
			}
			return true
		})
	}
	return interfaceToPackage
}

// ScanSharedDBHelpers dynamically scans package-level helper functions in lib/db/...
// and registers any helpers that call direct GORM DB executing methods (e.g. Paginate, PaginateScan).
func ScanSharedDBHelpers() {
	if _, err := os.Stat("lib/db"); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "warning: 'lib/db' directory not found from current working directory. Custom shared DB helper resolution is disabled.\n")
		return
	}

	type helperFunc struct {
		name  string
		calls []string
		isDB  bool
	}
	var helpers []*helperFunc
	helperDB := make(map[string]bool)

	_ = filepath.WalkDir("lib/db", func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil
		}

		ast.Inspect(f, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				return true
			}

			h := &helperFunc{name: fn.Name.Name}
			helpers = append(helpers, h)

			ast.Inspect(fn.Body, func(inner ast.Node) bool {
				call, ok := inner.(*ast.CallExpr)
				if !ok {
					return true
				}
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					callMethod := sel.Sel.Name
					if gormDBMethods[callMethod] {
						h.isDB = true
						helperDB[h.name] = true
					} else {
						h.calls = append(h.calls, callMethod)
					}
				} else if ident, ok := call.Fun.(*ast.Ident); ok {
					h.calls = append(h.calls, ident.Name)
				}
				return true
			})
			return true
		})
		return nil
	})

	// Run fixpoint loop to propagate DB-executing status transitively
	for {
		changed := false
		for _, h := range helpers {
			if h.isDB {
				continue
			}
			for _, called := range h.calls {
				if gormDBMethods[called] || helperDB[called] {
					h.isDB = true
					helperDB[h.name] = true
					changed = true
					break
				}
			}
		}
		if !changed {
			break
		}
	}

	// Add discovered helper functions to gormDBMethods
	for name := range helperDB {
		gormDBMethods[name] = true
	}
}
