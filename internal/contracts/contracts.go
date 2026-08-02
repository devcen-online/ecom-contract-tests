// Package contracts — контрактные тесты на базе OpenAPI-спек (FR-003).
//
// Валидирует, что ответы сервисов соответствуют схемам OpenAPI:
//   - статус-код ответа описан в спецификации для операции;
//   - тело ответа проходит валидацию по JSON Schema ответа;
//   - коды ошибок покрыты в спецификации.
package contracts

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

type Case struct {
	Name        string
	Method      string
	Path        string
	Status      int
	Body        any
	ExpectValid bool // false — тело ожидаемо невалидно (негативный кейс)
}

// Load загружает OpenAPI-спецификацию и валидирует её саму.
func Load(t *testing.T, specPath string) *openapi3.T {
	t.Helper()
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(specPath)
	if err != nil {
		t.Fatalf("загрузить %s: %v", specPath, err)
	}
	if err := doc.Validate(loader.Context); err != nil {
		t.Fatalf("спецификация %s невалидна: %v", specPath, err)
	}
	return doc
}

func Run(t *testing.T, specPath string, cases []Case) {
	t.Helper()
	doc := Load(t, specPath)

	for _, c := range cases {
		c := c
		t.Run(c.Name, func(t *testing.T) {
			op := findOperation(doc, c.Method, c.Path)
			if op == nil {
				t.Fatalf("операция %s %s не найдена в спеке", c.Method, c.Path)
			}
			resp, ok := op.Responses.Map()[fmt.Sprintf("%d", c.Status)]
			if !ok {
				t.Fatalf("статус %d не описан для %s %s", c.Status, c.Method, c.Path)
			}
			if c.Body == nil {
				return
			}
			schema := resp.Value.Content.Get("application/json").Schema
			if schema == nil {
				t.Fatal("у ответа нет application/json-схемы")
			}
			data, err := json.Marshal(c.Body)
			if err != nil {
				t.Fatal(err)
			}
			var raw any
			if err := json.Unmarshal(data, &raw); err != nil {
				t.Fatal(err)
			}
			err = schema.Value.VisitJSON(raw)
			if c.ExpectValid && err != nil {
				t.Fatalf("тело не соответствует схеме: %v", err)
			}
			if !c.ExpectValid && err == nil {
				t.Fatalf("ожидалось, что тело не пройдёт схему, но прошло")
			}
		})
	}
}

func findOperation(doc *openapi3.T, method, path string) *openapi3.Operation {
	p := doc.Paths.Find(path)
	if p == nil {
		return nil
	}
	switch method {
	case "GET":
		return p.Get
	case "POST":
		return p.Post
	case "PATCH":
		return p.Patch
	case "DELETE":
		return p.Delete
	}
	return nil
}
