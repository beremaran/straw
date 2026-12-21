package straw_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
)

func TestPublicSurface(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}

	dir := filepath.Dir(filename)

	fset := token.NewFileSet()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	var files []*ast.File
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, entry.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("ParseFile %s: %v", entry.Name(), err)
		}
		files = append(files, file)
	}

	if len(files) == 0 {
		t.Fatal("no non-test Go files found")
	}

	var got []string

	for _, file := range files {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !ast.IsExported(d.Name.Name) {
					continue
				}

				if d.Recv == nil || len(d.Recv.List) == 0 {
					got = append(got, d.Name.Name)
				} else {
					got = append(got, publicSurfaceReceiver(d.Recv.List[0].Type)+"."+d.Name.Name)
				}
			case *ast.GenDecl:
				switch d.Tok {
				case token.TYPE:
					for _, spec := range d.Specs {
						if ts, ok := spec.(*ast.TypeSpec); ok && ast.IsExported(ts.Name.Name) {
							got = append(got, ts.Name.Name)
						}
					}
				case token.VAR, token.CONST:
					for _, spec := range d.Specs {
						if vs, ok := spec.(*ast.ValueSpec); ok {
							for _, name := range vs.Names {
								if ast.IsExported(name.Name) {
									got = append(got, name.Name)
								}
							}
						}
					}
				default:
				}
			}
		}
	}

	sort.Strings(got)

	want := []string{
		"APIError",
		"APIError.Error",
		"BodyMode",
		"BodyMode.MarshalJSON",
		"BodyMode.UnmarshalJSON",
		"BodyModeInlineBase64",
		"BodyModeReceipt",
		"BoolPtr",
		"Client",
		"Client.CompleteReceipt",
		"Client.CreateReceipt",
		"Client.Do",
		"Client.DownloadReceipt",
		"Client.GetReceipt",
		"Client.UploadReceiptPart",
		"CreateReceiptInput",
		"ErrorResponse",
		"Header",
		"NewClient",
		"Option",
		"ParseBodyMode",
		"ParseReceiptDirection",
		"ParseReceiptState",
		"Receipt",
		"ReceiptDirection",
		"ReceiptDirection.MarshalJSON",
		"ReceiptDirection.UnmarshalJSON",
		"ReceiptDirectionRequest",
		"ReceiptDirectionResponse",
		"ReceiptState",
		"ReceiptState.MarshalJSON",
		"ReceiptState.UnmarshalJSON",
		"ReceiptStateAssigned",
		"ReceiptStateCancelled",
		"ReceiptStateConsumed",
		"ReceiptStateExpired",
		"ReceiptStateRejected",
		"ReceiptStateUploading",
		"ReceiptStateVerified",
		"ReceiptStateVerifying",
		"Request",
		"Request.MarshalJSON",
		"RequestBody",
		"Response",
		"ResponseBody",
		"RoutingHints",
		"Timing",
		"WithHTTPClient",
		"WithTimeout",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("public surface mismatch:\n got: %q\nwant: %q", got, want)
	}
}

func publicSurfaceReceiver(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return publicSurfaceReceiver(e.X)
	case *ast.ParenExpr:
		return publicSurfaceReceiver(e.X)
	case *ast.IndexExpr:
		return publicSurfaceReceiver(e.X)
	case *ast.IndexListExpr:
		return publicSurfaceReceiver(e.X)
	case *ast.ArrayType:
		return publicSurfaceReceiver(e.Elt)
	case *ast.SelectorExpr:
		return e.Sel.Name
	default:
		t := reflect.TypeOf(expr)
		if t == nil {
			return ""
		}

		return t.String()
	}
}
