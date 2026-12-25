package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kinetiq/internal/annotation"
	"kinetiq/internal/auth"
)

// TestNoResponseErrorMisuseInHelpers guards against helper functions returning a single `error`
// that call `return response.Error(...)` (which evaluates to nil in Fiber) being called in
// `if err := helper(...); err != nil` or `err := helper(...)` instead of `return helper(...)`.
func TestNoResponseErrorMisuseInHelpers(t *testing.T) {
	internalRoot := filepath.Clean("..")
	fset := token.NewFileSet()

	// Step 1: Collect functions per package dir that return a single `error` and contain `return response.Error(...)`.
	type parsedFile struct {
		path string
		pkg  string
		ast  *ast.File
	}
	var files []parsedFile
	// Map of pkg -> funcName -> true
	respErrHelpers := map[string]map[string]bool{}

	err := filepath.WalkDir(internalRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		pkgDir := filepath.Dir(path)
		files = append(files, parsedFile{path: path, pkg: pkgDir, ast: file})

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Type.Results == nil {
				continue
			}
			if len(fn.Type.Results.List) != 1 || !isErrorIdent(fn.Type.Results.List[0].Type) {
				continue
			}
			if isSingleFiberCtxParam(fn.Type.Params) || fn.Name.Name == "errorHandler" {
				continue
			}
			hasRespErr := false
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if fl, ok := n.(*ast.FuncLit); ok && isSingleFiberCtxParam(fl.Type.Params) {
					return false
				}
				if ret, ok := n.(*ast.ReturnStmt); ok && len(ret.Results) == 1 && isResponseErrorCall(ret.Results[0]) {
					hasRespErr = true
					return false
				}
				return true
			})
			if hasRespErr {
				if respErrHelpers[pkgDir] == nil {
					respErrHelpers[pkgDir] = map[string]bool{}
				}
				respErrHelpers[pkgDir][fn.Name.Name] = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk internal packages: %v", err)
	}

	// Step 2: Ensure any call to such a helper is ONLY inside a direct `return helper(...)`,
	// never assigned to an error variable (which would be nil!).
	for _, pf := range files {
		helpers := respErrHelpers[pf.pkg]
		if len(helpers) == 0 {
			continue
		}
		ast.Inspect(pf.ast, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok {
				return true
			}
			for _, rhs := range assign.Rhs {
				call, ok := rhs.(*ast.CallExpr)
				if !ok {
					continue
				}
				name := calledFuncName(call.Fun)
				if helpers[name] {
					pos := fset.Position(call.Pos())
					t.Errorf("%s:%d: %q returns nil from response.Error(...); do not assign its result (call `return %s(...)` or return `(bool, error)`)",
						pos.Filename, pos.Line, name, name)
				}
			}
			return true
		})
	}
}

func calledFuncName(expr ast.Expr) string {
	switch fn := expr.(type) {
	case *ast.Ident:
		return fn.Name
	case *ast.SelectorExpr:
		return fn.Sel.Name
	default:
		return ""
	}
}

func isErrorIdent(expr ast.Expr) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == "error"
}

func isSingleFiberCtxParam(params *ast.FieldList) bool {
	if params == nil || len(params.List) != 1 || len(params.List[0].Names) > 1 {
		return false
	}
	star, ok := params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "fiber" && sel.Sel.Name == "Ctx"
}

func isResponseErrorCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "response" && sel.Sel.Name == "Error"
}

type unauthStubClient struct{}

func (unauthStubClient) ValidateSession(_ string) (*auth.IntrospectResponse, error) {
	return &auth.IntrospectResponse{Authenticated: false}, nil
}

// TestAllAPIRoutesRejectUnauthenticated verifies that every registered /api/v1/* route
// (except explicit public ingestion endpoints) rejects unauthenticated requests.
func TestAllAPIRoutesRejectUnauthenticated(t *testing.T) {
	c := &Container{
		AuthClient:        unauthStubClient{},
		AnnotationHandler: annotation.NewHandler(nil, nil, unauthStubClient{}, nil, nil),
	}
	fiberApp := SetupWithContainer(c)

	publicIngest := map[string]bool{
		"/api/v1/ingest":                       true,
		"/api/v1/identify":                     true,
		"/api/v1/alias":                        true,
		"/api/v1/setup/status":                 true,
		"/api/v1/setup":                        true,
		"/api/v1/public/dashboards/:slug":      true,
		"/api/v1/public/dashboards/:slug/data": true,
	}

	for _, r := range fiberApp.GetRoutes(true) {
		if r.Method == http.MethodHead || r.Method == http.MethodOptions {
			continue
		}
		if !strings.HasPrefix(r.Path, "/api/v1/") {
			continue
		}
		if publicIngest[r.Path] {
			continue
		}

		testPath := strings.ReplaceAll(r.Path, ":projectID", "00000000-0000-0000-0000-000000000001")
		testPath = strings.ReplaceAll(testPath, ":keyID", "00000000-0000-0000-0000-000000000002")
		testPath = strings.ReplaceAll(testPath, ":insightId", "00000000-0000-0000-0000-000000000003")
		testPath = strings.ReplaceAll(testPath, ":ruleID", "00000000-0000-0000-0000-000000000004")
		testPath = strings.ReplaceAll(testPath, ":annId", "00000000-0000-0000-0000-000000000005")
		testPath = strings.ReplaceAll(testPath, ":distinctId", "user-1")
		testPath = strings.ReplaceAll(testPath, ":distinctID", "user-1")
		testPath = strings.ReplaceAll(testPath, ":filename", "test.sql.gz")

		req := httptest.NewRequest(r.Method, testPath, nil)
		resp, err := fiberApp.Test(req)
		if err != nil {
			t.Fatalf("%s %s: request error: %v", r.Method, r.Path, err)
		}
		if resp.StatusCode != http.StatusUnauthorized && resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s %s: expected 401/403 without auth, got %d", r.Method, r.Path, resp.StatusCode)
		}
	}
}

func TestHealthzSecurityHeaders(t *testing.T) {
	c := &Container{
		AuthClient: unauthStubClient{},
	}
	fiberApp := SetupWithContainer(c)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	resp, err := fiberApp.Test(req)
	if err != nil {
		t.Fatalf("GET /healthz failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options: nosniff, got %q", got)
	}
}
