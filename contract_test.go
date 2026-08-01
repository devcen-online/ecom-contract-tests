package contract_tests

import (
	"testing"

	"github.com/devcen-online/ecom-contract-tests/internal/contracts"
	"github.com/getkin/kin-openapi/openapi3"
)

func TestPIMContract(t *testing.T) {
	contracts.Run(t, "specs/openapi.pim.yaml", []contracts.Case{
		{
			Name: "GET /health 200 — валидный health-ответ (BDD-032#S-4)",
			Method: "GET", Path: "/health", Status: 200,
			Body:         map[string]any{"status": "ok"},
			ExpectValid: true,
		},
		{
			Name: "GET /products 200 — валидный список товаров",
			Method: "GET", Path: "/products", Status: 200,
			Body: []map[string]any{
				{"product_id": 1, "unit_id": "unit-0", "name": "Товар 1", "category_id": 2, "status": "active"},
				{"product_id": 2, "unit_id": "unit-1", "name": "Товар 2", "category_id": 3, "status": "draft"},
			},
			ExpectValid: true,
		},
		{
			Name: "GET /products 200 — статус вне enum невалиден",
			Method: "GET", Path: "/products", Status: 200,
			Body:         []map[string]any{{"product_id": 1, "unit_id": "unit-0", "name": "x", "category_id": 1, "status": "deleted"}},
			ExpectValid: false,
		},
		{
			Name: "GET /products 200 — нет обязательного поля",
			Method: "GET", Path: "/products", Status: 200,
			Body:         []map[string]any{{"product_id": 1, "unit_id": "unit-0"}},
			ExpectValid: false,
		},
		{
			Name: "POST /products 422 — ошибка валидации по конвенции",
			Method: "POST", Path: "/products", Status: 422,
			Body:         map[string]any{"code": "VALIDATION_ERROR", "message": "name: required"},
			ExpectValid: true,
		},
		{
			Name: "GET /products/1 404 — ошибка по конвенции",
			Method: "GET", Path: "/products/{product_id}", Status: 404,
			Body:         map[string]any{"code": "NOT_FOUND", "message": "product 1 not found"},
			ExpectValid: true,
		},
	})
}

func TestOffersContract(t *testing.T) {
	contracts.Run(t, "specs/openapi.offers.yaml", []contracts.Case{
		{
			Name: "GET /health 200 — валидный health-ответ (BDD-032#S-4)",
			Method: "GET", Path: "/health", Status: 200,
			Body:         map[string]any{"status": "ok"},
			ExpectValid: true,
		},
		{
			Name: "GET /offers 200 — multi-unit офферы одного товара",
			Method: "GET", Path: "/offers", Status: 200,
			Body: []map[string]any{
				{"offer_id": 1, "product_id": 10, "unit_id": "unit-0", "seller_id": "seller-unit-0", "price": 100, "stock": 5, "category_id": 2},
				{"offer_id": 2, "product_id": 10, "unit_id": "unit-1", "seller_id": "seller-unit-1", "price": 120, "stock": 0, "category_id": 2},
			},
			ExpectValid: true,
		},
		{
			Name: "GET /offers 200 — отрицательная цена невалидна",
			Method: "GET", Path: "/offers", Status: 200,
			Body:         []map[string]any{{"offer_id": 1, "product_id": 10, "unit_id": "unit-0", "seller_id": "s", "price": -5, "stock": 1, "category_id": 2}},
			ExpectValid: false,
		},
		{
			Name: "POST /offers 201 — валидный оффер",
			Method: "POST", Path: "/offers", Status: 201,
			Body:         map[string]any{"offer_id": 3, "product_id": 10, "unit_id": "unit-2", "seller_id": "seller-unit-2", "price": 200, "stock": 10, "category_id": 2},
			ExpectValid: true,
		},
		{
			Name: "POST /offers 422 — ошибка валидации",
			Method: "POST", Path: "/offers", Status: 422,
			Body:         map[string]any{"code": "VALIDATION_ERROR", "message": "price: required"},
			ExpectValid: true,
		},
		{
			Name: "GET /offers/1 404 — ошибка по конвенции",
			Method: "GET", Path: "/offers/{offer_id}", Status: 404,
			Body:         map[string]any{"code": "NOT_FOUND", "message": "offer 1 not found"},
			ExpectValid: true,
		},
	})
}

// TestNo500ForValidationErrors — BDD-032#S-5 / NFR-003: если операция
// документирует 422 (ошибка валидации), она не должна документировать 500:
// невалидный запрос возвращает конкретный код валидации, а не 500.
func TestNo500ForValidationErrors(t *testing.T) {
	for _, spec := range []string{"specs/openapi.pim.yaml", "specs/openapi.offers.yaml"} {
		doc := contracts.Load(t, spec)
		for path, item := range doc.Paths.Map() {
			for _, op := range []*openapi3.Operation{item.Get, item.Post} {
				if op == nil {
					continue
				}
				resp := op.Responses.Map()
				if _, has422 := resp["422"]; has422 {
					if _, has500 := resp["500"]; has500 {
						t.Errorf("%s: операция %s документирует 500 при наличии 422 (NFR-003)", path, spec)
					}
				}
			}
		}
	}
}
