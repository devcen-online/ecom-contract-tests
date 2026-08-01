package coverage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestBuildPercent(t *testing.T) {
	doc := testSpec(t, map[string]any{
		"openapi": "3.0.3",
		"info":    map[string]any{"title": "t", "version": "0.1.0"},
		"paths": map[string]any{
			"/health": map[string]any{"get": map[string]any{"responses": map[string]any{
				"200": map[string]any{"description": "ok"},
			}}},
			"/items": map[string]any{
				"get": map[string]any{"responses": map[string]any{
					"200": map[string]any{"description": "ok"},
				}},
				"post": map[string]any{"responses": map[string]any{
					"201": map[string]any{"description": "created"},
				}},
			},
		},
	})

	svc := Service{Name: "test", Spec: "spec.yaml", Operations: []string{"GET /health", "GET /items"}}
	e, err := Build(doc, svc)
	if err != nil {
		t.Fatal(err)
	}
	if e.Total != 3 || e.Covered != 2 || e.Percent != 66.7 {
		t.Fatalf("want total=3 covered=2 percent=66.7, got %+v", e)
	}
}

func TestBuildUnknownOperation(t *testing.T) {
	doc := testSpec(t, map[string]any{
		"openapi": "3.0.3",
		"info":    map[string]any{"title": "t", "version": "0.1.0"},
		"paths":   map[string]any{},
	})
	_, err := Build(doc, Service{Name: "t", Spec: "s.yaml", Operations: []string{"GET /nope"}})
	if err == nil {
		t.Fatal("несуществующая операция должна давать ошибку")
	}
}

func testSpec(t *testing.T, spec map[string]any) *openapi3.T {
	t.Helper()
	path := filepath.Join(t.TempDir(), "spec.yaml")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := json.NewEncoder(f).Encode(spec); err != nil {
		t.Fatal(err)
	}
	doc, err := LoadSpec(path)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestReportProducesCoverageReport(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "spec.yaml")
	if err := os.WriteFile(specPath, []byte(`openapi: 3.0.3
info:
  title: t
  version: 0.1.0
paths:
  /health:
    get:
      responses:
        "200":
          description: ok
`), 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "coverage.yml")
	if err := os.WriteFile(manifestPath, []byte(`services:
  - name: svc
    spec: `+specPath+`
    operations:
      - "GET /health"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(dir, "coverage-report.json")
	entries, err := Report(manifestPath, outPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Service != "svc" || entries[0].Percent != 100 {
		t.Fatalf("неожиданный отчёт: %+v", entries)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed []ReportEntry
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("coverage-report.json не валиден: %v", err)
	}
	if len(parsed) != 1 || parsed[0].Covered != 1 {
		t.Fatalf("содержимое отчёта не совпадает: %+v", parsed)
	}
}
