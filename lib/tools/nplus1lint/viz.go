package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type edge struct {
	usecase        string
	repo           string
	isNPlus1       bool
	isCrossService bool
}

// GenerateMermaidDiagram scans all target files and prints a Mermaid flowchart
// representing Usecase -> Repository -> DB Model dependencies, highlighting N+1 paths.
func GenerateMermaidDiagram(files []string, dbMethods map[string]bool, grpcPropagatedMethods map[string]bool, interfaceToPackage map[string]string) error {
	// 1. Build Repository Method to DB Model / gRPC service mapping
	repoToModel := make(map[string]string)
	repoToService := make(map[string]string)
	structToTable := make(map[string]string)
	packageToPrimaryTable := make(map[string]string)

	// Collect repository files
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

	for _, path := range repoFiles {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			continue
		}

		clientTypes := collectGRPCClientTypes(f)
		packageName := f.Name.Name

		ast.Inspect(f, func(n ast.Node) bool {
			fn, ok := n.(*ast.FuncDecl)
			if !ok {
				return true
			}

			// Extract interface mapping from constructor (non-method function)
			if fn.Recv == nil {
				return true
			}

			structName, tableName := extractTableName(fn)
			if structName != "" && tableName != "" {
				structToTable[structName] = tableName
				cleanPkgName := strings.TrimSuffix(packageName, "_repository")
				if packageToPrimaryTable[packageName] == "" || strings.Contains(strings.ToLower(structName), cleanPkgName) {
					packageToPrimaryTable[packageName] = tableName
				}
				return true
			}

			methodName := fn.Name.Name
			qualifiedMethod := packageName + "." + methodName

			ast.Inspect(fn.Body, func(inner ast.Node) bool {
				call, ok := inner.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}

				if gormDBMethods[sel.Sel.Name] {
					model := resolveGORMTarget(fn, call)
					if model != "" {
						repoToModel[qualifiedMethod] = model
					}
				} else {
					receiverName := resolveReceiverFieldName(sel)
					if receiverName != "" {
						if typeName, isGRPC := clientTypes[receiverName]; isGRPC {
							serviceName := cleanServiceName(typeName)
							if serviceName != "" {
								repoToService[qualifiedMethod] = serviceName
							}
						}
					}
				}
				return true
			})
			return true
		})
	}

	// 2. Scan Usecases to map Usecase Methods to Repository Methods
	var edges []edge
	seenEdges := make(map[string]int) // maps "usecase:repo" to index in edges

	for _, path := range files {
		// Only scan usecases
		if !strings.Contains(path, "/usecase/") {
			continue
		}

		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			continue
		}

		repoFields := collectPackageRepoFieldTypes(path)

		visitor := &vizVisitor{
			repoFields:            repoFields,
			repoToModel:           repoToModel,
			dbMethods:             dbMethods,
			grpcPropagatedMethods: grpcPropagatedMethods,
			interfaceToPackage:    interfaceToPackage,
			edges:                 &edges,
			seenEdges:             seenEdges,
		}
		ast.Walk(visitor, f)
	}

	if len(edges) == 0 {
		fmt.Println("No data flow mappings discovered in the target files.")
		return nil
	}

	// 3. Print Mermaid Diagram
	fmt.Println("```mermaid")
	fmt.Println("graph LR")
	fmt.Println("    %% Usecase to Repository to Database Model dependency flow")
	fmt.Println("    %% Highlighted paths represent detected N+1 query patterns")
	fmt.Println()

	// Group and sort usecases, repos for deterministic output
	usecases := make(map[string]bool)
	repos := make(map[string]bool)

	nplus1Usecases := make(map[string]bool)
	nplus1Repos := make(map[string]bool)

	hasCrossService := false
	for _, e := range edges {
		usecases[e.usecase] = true
		repos[e.repo] = true
		if e.isNPlus1 {
			nplus1Usecases[e.usecase] = true
			nplus1Repos[e.repo] = true
		}
		if e.isCrossService {
			hasCrossService = true
		}
	}

	var sortedUsecases, sortedRepos []string
	for k := range usecases {
		sortedUsecases = append(sortedUsecases, k)
	}
	for k := range repos {
		sortedRepos = append(sortedRepos, k)
	}
	sort.Strings(sortedUsecases)
	sort.Strings(sortedRepos)

	fmt.Println("    subgraph Usecases")
	for _, uc := range sortedUsecases {
		fmt.Printf("        uc_%s[\"usecase.%s\"]\n", uc, uc)
	}
	fmt.Println("    end")
	fmt.Println()

	fmt.Println("    subgraph Repositories")
	// Group repos by package name to render them in separate nested subgraphs (boxes)
	repoGroups := make(map[string][]string)
	for _, rp := range sortedRepos {
		parts := strings.SplitN(rp, ".", 2)
		var pkg, method string
		if len(parts) == 2 {
			pkg = parts[0]
			method = parts[1]
		} else {
			pkg = "unknown_repository"
			method = rp
		}
		repoGroups[pkg] = append(repoGroups[pkg], method)
	}

	var sortedPackages []string
	for pkg := range repoGroups {
		sortedPackages = append(sortedPackages, pkg)
	}
	sort.Strings(sortedPackages)

	for _, pkg := range sortedPackages {
		fmt.Printf("        subgraph %s[\"%s\"]\n", pkg, pkg)
		methods := repoGroups[pkg]
		sort.Strings(methods)
		for _, m := range methods {
			qualified := pkg + "." + m
			nodeID := strings.ReplaceAll(qualified, ".", "_")
			fmt.Printf("            repo_%s[\"%s\"]\n", nodeID, m)
		}
		fmt.Println("        end")
	}
	fmt.Println("    end")
	fmt.Println()

	fmt.Println("    subgraph Models")
	renderedModels := make(map[string]bool)
	for _, rp := range sortedRepos {
		if model, exists := repoToModel[rp]; exists {
			parts := strings.SplitN(rp, ".", 2)
			packageName := parts[0]
			nodeID := getModelNodeID(packageName, model, structToTable, packageToPrimaryTable)
			if renderedModels[nodeID] {
				continue
			}
			renderedModels[nodeID] = true
			label := getModelLabel(packageName, model, structToTable, packageToPrimaryTable)
			fmt.Printf("        %s[(\"%s\")]\n", nodeID, label)
		}
	}
	fmt.Println("    end")
	fmt.Println()

	services := make(map[string]bool)
	hasUnknownService := false
	for _, e := range edges {
		if e.isCrossService {
			if serviceName, exists := repoToService[e.repo]; exists {
				services[serviceName] = true
			} else {
				hasUnknownService = true
			}
		}
	}

	if hasCrossService {
		fmt.Println("    subgraph gRPC[\"gRPC Services\"]")
		var sortedServices []string
		for s := range services {
			sortedServices = append(sortedServices, s)
		}
		sort.Strings(sortedServices)
		for _, s := range sortedServices {
			fmt.Printf("        grpc_%s[(\"%s\")]\n", s, s)
		}
		if hasUnknownService {
			fmt.Println("        grpc_UnknownService[(\"Remote DB\")]")
		}
		fmt.Println("    end")
		fmt.Println()
	}

	// Print relationship edges
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].usecase == edges[j].usecase {
			return edges[i].repo < edges[j].repo
		}
		return edges[i].usecase < edges[j].usecase
	})

	for _, e := range edges {
		repoNodeID := strings.ReplaceAll(e.repo, ".", "_")
		if e.isNPlus1 {
			if e.isCrossService {
				fmt.Printf("    uc_%s == \"N+1 gRPC\" ==> repo_%s\n", e.usecase, repoNodeID)
			} else {
				fmt.Printf("    uc_%s == \"N+1 Loop\" ==> repo_%s\n", e.usecase, repoNodeID)
			}
		} else {
			fmt.Printf("    uc_%s --> repo_%s\n", e.usecase, repoNodeID)
		}
	}
	fmt.Println()

	for _, rp := range sortedRepos {
		repoNodeID := strings.ReplaceAll(rp, ".", "_")
		if model, exists := repoToModel[rp]; exists {
			parts := strings.SplitN(rp, ".", 2)
			packageName := parts[0]
			modelNodeID := getModelNodeID(packageName, model, structToTable, packageToPrimaryTable)
			fmt.Printf("    repo_%s --> %s\n", repoNodeID, modelNodeID)
		}
	}

	// Cross-service repo → gRPC edges
	crossServiceRepos := make(map[string]bool)
	for _, e := range edges {
		if e.isCrossService {
			crossServiceRepos[e.repo] = true
		}
	}
	for _, rp := range sortedRepos {
		repoNodeID := strings.ReplaceAll(rp, ".", "_")
		if crossServiceRepos[rp] {
			if serviceName, exists := repoToService[rp]; exists {
				fmt.Printf("    repo_%s -. \"gRPC\" .-> grpc_%s\n", repoNodeID, serviceName)
			} else {
				fmt.Printf("    repo_%s -. \"gRPC\" .-> grpc_UnknownService\n", repoNodeID)
			}
		}
	}
	fmt.Println()

	// Styling N+1 Hotspots
	fmt.Println("    %% Styling N+1 Hotspots")
	fmt.Println("    classDef nplus1Node stroke:#ff5c5c,stroke-width:2px,stroke-dasharray: 5 5;")
	fmt.Println("    classDef crossSvcNode stroke:#c678dd,stroke-width:2px;")

	var nplus1Nodes []string
	for uc := range nplus1Usecases {
		nplus1Nodes = append(nplus1Nodes, "uc_"+uc)
	}
	for rp := range nplus1Repos {
		nplus1Nodes = append(nplus1Nodes, "repo_"+strings.ReplaceAll(rp, ".", "_"))
	}
	if len(nplus1Nodes) > 0 {
		sort.Strings(nplus1Nodes)
		fmt.Printf("    class %s nplus1Node;\n", strings.Join(nplus1Nodes, ","))
	}
	if hasCrossService {
		var crossSvcNodes []string
		for rp := range crossServiceRepos {
			repoNodeID := strings.ReplaceAll(rp, ".", "_")
			crossSvcNodes = append(crossSvcNodes, "repo_"+repoNodeID)
		}
		for s := range services {
			crossSvcNodes = append(crossSvcNodes, "grpc_"+s)
		}
		if hasUnknownService {
			crossSvcNodes = append(crossSvcNodes, "grpc_UnknownService")
		}
		sort.Strings(crossSvcNodes)
		fmt.Printf("    class %s crossSvcNode;\n", strings.Join(crossSvcNodes, ","))
	}

	fmt.Println("```")

	return nil
}

type vizVisitor struct {
	funcName              string
	loopDepth             int
	repoFields            map[string]string
	repoToModel           map[string]string
	dbMethods             map[string]bool
	grpcPropagatedMethods map[string]bool
	interfaceToPackage    map[string]string
	edges                 *[]edge
	seenEdges             map[string]int
}

func (v *vizVisitor) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return nil
	}

	switch n := node.(type) {
	case *ast.FuncDecl:
		fnVisitor := *v
		fnVisitor.funcName = n.Name.Name
		fnVisitor.loopDepth = 0
		return &fnVisitor

	case *ast.ForStmt, *ast.RangeStmt:
		// Skip constant bounded ranges
		if rangeStmt, ok := n.(*ast.RangeStmt); ok {
			if isConstantBoundedRange(rangeStmt.X) {
				return nil
			}
		} else if forStmt, ok := n.(*ast.ForStmt); ok {
			if isConstantBoundedFor(forStmt) {
				return nil
			}
		}
		loopVisitor := *v
		loopVisitor.loopDepth++
		return &loopVisitor

	case *ast.CallExpr:
		if v.funcName != "" {
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
				receiverName := resolveReceiverFieldName(sel)
				if receiverName != "" {
					if interfaceName, isRepo := v.repoFields[receiverName]; isRepo {
						methodName := sel.Sel.Name
						pkgName := getPackageName(interfaceName, v.interfaceToPackage)
						qualifiedMethod := pkgName + "." + methodName

						_, hasModel := v.repoToModel[qualifiedMethod]
						if hasModel || v.dbMethods[qualifiedMethod] {
							key := v.funcName + ":" + qualifiedMethod
							isNPlus1 := v.loopDepth > 0
							isCrossSvc := v.grpcPropagatedMethods[qualifiedMethod]

							if idx, exists := v.seenEdges[key]; exists {
								if isNPlus1 {
									(*v.edges)[idx].isNPlus1 = true
								}
							} else {
								*v.edges = append(*v.edges, edge{
									usecase:        v.funcName,
									repo:           qualifiedMethod,
									isNPlus1:       isNPlus1,
									isCrossService: isCrossSvc,
								})
								v.seenEdges[key] = len(*v.edges) - 1
							}
						}
					}
				}
			}
		}
	}
	return v
}

func resolveGORMTarget(fn *ast.FuncDecl, call *ast.CallExpr) string {
	// 1. Walk the selector chain to look for .Table("name") or .Model(&Struct{})
	var target string

	var findTableOrModel func(expr ast.Expr)
	findTableOrModel = func(expr ast.Expr) {
		if expr == nil || target != "" {
			return
		}

		if c, ok := expr.(*ast.CallExpr); ok {
			if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
				if sel.Sel.Name == "Table" && len(c.Args) > 0 {
					if bl, ok := c.Args[0].(*ast.BasicLit); ok && bl.Kind == token.STRING {
						target = strings.Trim(bl.Value, "\"`'")
						return
					}
				}
				if sel.Sel.Name == "Model" && len(c.Args) > 0 {
					arg := c.Args[0]
					if ue, ok := arg.(*ast.UnaryExpr); ok && ue.Op == token.AND {
						arg = ue.X
					}
					if cl, ok := arg.(*ast.CompositeLit); ok {
						target = typeNameString(cl.Type)
						return
					}
				}
			}
			if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
				findTableOrModel(sel.X)
			}
		} else if sel, ok := expr.(*ast.SelectorExpr); ok {
			findTableOrModel(sel.X)
		}
	}

	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		findTableOrModel(sel.X)
	}

	if target != "" {
		return target
	}

	// 2. Fallback: Resolve the destination argument of GORM executing methods (e.g. Find(&dest))
	if len(call.Args) == 0 {
		return ""
	}
	arg := call.Args[0]

	// Handle address-of: &dest
	if ue, ok := arg.(*ast.UnaryExpr); ok && ue.Op == token.AND {
		arg = ue.X
	}

	// 2a. Literal: &User{}
	if cl, ok := arg.(*ast.CompositeLit); ok {
		return typeNameString(cl.Type)
	}

	// 2b. Identifier: &users
	if ident, ok := arg.(*ast.Ident); ok {
		varName := ident.Name

		// Skip common non-model GORM pointers
		if varName == "count" || varName == "exists" || varName == "existsVal" ||
			varName == "err" || varName == "ok" {
			return ""
		}

		// Look for parameter type
		if fn.Type.Params != nil {
			for _, field := range fn.Type.Params.List {
				for _, name := range field.Names {
					if name.Name == varName {
						return cleanTypeString(field.Type)
					}
				}
			}
		}

		// Look for local variable assignments in the function body
		var resolvedType string
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if n == nil || resolvedType != "" {
				return false
			}
			if decl, ok := n.(*ast.DeclStmt); ok {
				if gd, ok := decl.Decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
					for _, spec := range gd.Specs {
						if vs, ok := spec.(*ast.ValueSpec); ok {
							for _, name := range vs.Names {
								if name.Name == varName {
									resolvedType = cleanTypeString(vs.Type)
									return false
								}
							}
						}
					}
				}
			}
			if assign, ok := n.(*ast.AssignStmt); ok {
				for i, lhs := range assign.Lhs {
					if lhsIdent, ok := lhs.(*ast.Ident); ok && lhsIdent.Name == varName {
						if i < len(assign.Rhs) {
							rhs := assign.Rhs[i]
							// Handle &User{}
							if ue, ok := rhs.(*ast.UnaryExpr); ok && ue.Op == token.AND {
								rhs = ue.X
							}
							if cl, ok := rhs.(*ast.CompositeLit); ok {
								resolvedType = cleanTypeString(cl.Type)
							} else if c, ok := rhs.(*ast.CallExpr); ok {
								// Handle make([]User, 0)
								if makeIdent, ok := c.Fun.(*ast.Ident); ok && makeIdent.Name == "make" && len(c.Args) > 0 {
									resolvedType = cleanTypeString(c.Args[0])
								}
							}
						}
						return false
					}
				}
			}
			return true
		})
		if resolvedType != "" {
			return resolvedType
		}

		return capitalize(varName)
	}

	return ""
}

// cleanTypeString cleans slice/pointer suffixes to get the base type (e.g. []addressModel -> addressModel)
func cleanTypeString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.ArrayType:
		return cleanTypeString(t.Elt)
	case *ast.StarExpr:
		return cleanTypeString(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return typeNameString(t.X) + "." + t.Sel.Name
	default:
		return typeNameString(expr)
	}
}

func capitalize(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func collectGRPCClientTypes(f *ast.File) map[string]string {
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
			if strings.HasSuffix(typeName, "Client") {
				for _, name := range field.Names {
					fields[name.Name] = typeName
				}
			}
		}
		return true
	})

	return fields
}

func cleanServiceName(typeName string) string {
	name := typeName
	if idx := strings.Index(name, "."); idx != -1 {
		name = name[idx+1:]
	}
	name = strings.TrimSuffix(name, "Client")
	return name
}

func collectRepoFieldTypes(f *ast.File) map[string]string {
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
			if strings.Contains(typeName, "Repository") || strings.Contains(typeName, "Repo") {
				baseType := typeName
				if idx := strings.Index(baseType, "."); idx != -1 {
					baseType = baseType[idx+1:]
				}
				for _, name := range field.Names {
					fields[name.Name] = baseType
				}
			}
		}
		return true
	})

	return fields
}

func interfaceToPackageName(name string) string {
	var parts []string
	var current []rune
	for _, r := range name {
		if r >= 'A' && r <= 'Z' {
			if len(current) > 0 {
				parts = append(parts, strings.ToLower(string(current)))
				current = nil
			}
		}
		current = append(current, r)
	}
	if len(current) > 0 {
		parts = append(parts, strings.ToLower(string(current)))
	}
	return strings.Join(parts, "_")
}

func extractTableName(fn *ast.FuncDecl) (structName string, tableName string) {
	if fn.Name.Name != "TableName" || fn.Recv == nil || len(fn.Recv.List) == 0 {
		return "", ""
	}
	structName = cleanTypeString(fn.Recv.List[0].Type)

	var table string
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		ret, ok := n.(*ast.ReturnStmt)
		if !ok || len(ret.Results) == 0 {
			return true
		}
		lit, ok := ret.Results[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		table = strings.Trim(lit.Value, "\"`'")
		return false
	})

	return structName, table
}

func getModelNodeID(packageName string, modelName string, structToTable, packageToPrimaryTable map[string]string) string {
	if tableName, resolved := resolveTableName(packageName, modelName, structToTable, packageToPrimaryTable); resolved {
		return "table_" + tableName
	}
	return "model_" + modelName
}

func getModelLabel(packageName string, modelName string, structToTable, packageToPrimaryTable map[string]string) string {
	if tableName, resolved := resolveTableName(packageName, modelName, structToTable, packageToPrimaryTable); resolved {
		return "Table: " + tableName
	}
	if strings.ToLower(modelName) == modelName {
		return "Table: " + modelName
	}
	return "Model: " + modelName
}

func resolveTableName(packageName string, modelName string, structToTable, packageToPrimaryTable map[string]string) (string, bool) {
	if tableName, exists := structToTable[modelName]; exists {
		return tableName, true
	}
	if tableName, exists := packageToPrimaryTable[packageName]; exists {
		return tableName, true
	}
	return "", false
}

func extractInterfaceFromConstructor(fn *ast.FuncDecl) string {
	if fn.Name.Name != "New" || fn.Type == nil || fn.Type.Results == nil || len(fn.Type.Results.List) == 0 {
		return ""
	}
	typeName := cleanTypeString(fn.Type.Results.List[0].Type)
	if idx := strings.Index(typeName, "."); idx != -1 {
		typeName = typeName[idx+1:]
	}
	return typeName
}

func getPackageName(interfaceName string, interfaceToPackage map[string]string) string {
	if pkg, exists := interfaceToPackage[interfaceName]; exists {
		return pkg
	}
	return interfaceToPackageName(interfaceName)
}

func collectPackageRepoFieldTypes(filePath string) map[string]string {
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
		for k, v := range collectRepoFieldTypes(f) {
			fields[k] = v
		}
	}
	return fields
}
