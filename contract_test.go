package contract_tests

import (
	"testing"

	"github.com/devcen-online/ecom-contract-tests/internal/contracts"
	"github.com/getkin/kin-openapi/openapi3"
)

func TestPIMContract(t *testing.T) {
	contracts.Run(t, "specs/openapi.pim.yaml", []contracts.Case{
		{
			Name: "GET /health 200 — валидный health-ответ",
			Method: "GET", Path: "/health", Status: 200,
			Body:         map[string]any{"status": "ok"},
			ExpectValid: true,
		},
		{
			Name: "GET /products 200 — валидный список товаров",
			Method: "GET", Path: "/products", Status: 200,
			Body: []map[string]any{
				{"product_id": 1, "unit_id": "unit-0", "name": "Товар 1", "category_ids": []int{2}, "status": "active"},
				{"product_id": 2, "unit_id": "unit-1", "name": "Товар 2", "category_ids": []int{3}, "status": "draft"},
			},
			ExpectValid: true,
		},
		{
			Name: "GET /products 200 — статус вне enum невалиден",
			Method: "GET", Path: "/products", Status: 200,
			Body:         []map[string]any{{"product_id": 1, "unit_id": "unit-0", "name": "x", "category_ids": []int{1}, "status": "deleted"}},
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
			Name: "POST /products 422 — цена 0 (PRICE_GT_ZERO, BDD-034 S-3)",
			Method: "POST", Path: "/products", Status: 422,
			Body:         map[string]any{"code": "PRICE_GT_ZERO", "message": "price: must be > 0"},
			ExpectValid: true,
		},
		{
			Name: "GET /products/1 200 — карточка товара с офферами (FR-010, S-25)",
			Method: "GET", Path: "/products/{product_id}", Status: 200,
			Body: map[string]any{
				"product_id": 1, "unit_id": "unit-0", "name": "Чайник 1,5 л", "status": "active",
				"offers": []map[string]any{
					{"offer_id": 10, "unit_id": "u-a", "seller_id": "u-a", "price": 900, "stock": 3},
					{"offer_id": 11, "unit_id": "u-b", "seller_id": "u-b", "price": 950, "stock": 7},
				},
			},
			ExpectValid: true,
		},
		{
			Name: "GET /products/1 404 — ошибка по конвенции",
			Method: "GET", Path: "/products/{product_id}", Status: 404,
			Body:         map[string]any{"code": "NOT_FOUND", "message": "product 1 not found"},
			ExpectValid: true,
		},
		{
			Name: "PATCH /products/1 200 — обновление товара (FR-001, S-1)",
			Method: "PATCH", Path: "/products/{product_id}", Status: 200,
			Body:         map[string]any{"product_id": 1, "unit_id": "unit-0", "name": "Чайник 1,5 л с крышкой", "status": "active"},
			ExpectValid: true,
		},
		{
			Name: "DELETE /products/1 204 — soft-delete (FR-001, S-1)",
			Method: "DELETE", Path: "/products/{product_id}", Status: 204,
			Body:         nil,
			ExpectValid: true,
		},
		{
			Name: "GET /units/u-1 200 — статус unit (FR-002, S-4)",
			Method: "GET", Path: "/units/{unit_id}", Status: 200,
			Body:         map[string]any{"unit_id": "u-1", "name": "Продавец 1", "status": "active"},
			ExpectValid: true,
		},
		{
			Name: "PATCH /units/u-1/status 200 — разрешённый переход (FR-002, S-4)",
			Method: "PATCH", Path: "/units/{unit_id}/status", Status: 200,
			Body:         map[string]any{"unit_id": "u-1", "name": "Продавец 1", "status": "suspended"},
			ExpectValid: true,
		},
		{
			Name: "PATCH /units/u-1/status 409 — запрещённый переход (FR-002, S-5)",
			Method: "PATCH", Path: "/units/{unit_id}/status", Status: 409,
			Body:         map[string]any{"code": "INVALID_STATUS_TRANSITION", "message": "closed -> active forbidden"},
			ExpectValid: true,
		},
	})
}

func TestOffersContract(t *testing.T) {
	contracts.Run(t, "specs/openapi.offers.yaml", []contracts.Case{
		{
			Name: "GET /health 200 — валидный health-ответ",
			Method: "GET", Path: "/health", Status: 200,
			Body:         map[string]any{"status": "ok"},
			ExpectValid: true,
		},
		{
			Name: "GET /offers 200 — multi-unit офферы одного товара",
			Method: "GET", Path: "/offers", Status: 200,
			Body: map[string]any{
				"items": []map[string]any{
					{"offer_id": 1, "product_id": 10, "unit_id": "unit-0", "seller_id": "seller-unit-0", "price": 100, "stock": 5, "category_id": 2},
					{"offer_id": 2, "product_id": 10, "unit_id": "unit-1", "seller_id": "seller-unit-1", "price": 120, "stock": 0, "category_id": 2},
				},
				"total": 2,
			},
			ExpectValid: true,
		},
		{
			Name: "GET /offers 200 — отрицательная цена невалидна",
			Method: "GET", Path: "/offers", Status: 200,
			Body: map[string]any{
				"items": []map[string]any{{"offer_id": 1, "product_id": 10, "unit_id": "unit-0", "seller_id": "s", "price": -5, "stock": 1, "category_id": 2}},
				"total": 1,
			},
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
			Name: "POST /offers 422 — оффер без unit_id (UNIT_REQUIRED, BDD-034 S-8)",
			Method: "POST", Path: "/offers", Status: 422,
			Body:         map[string]any{"code": "UNIT_REQUIRED", "message": "unit_id: required"},
			ExpectValid: true,
		},
		{
			Name: "GET /offers/1 404 — ошибка по конвенции (включая IDOR, S-9)",
			Method: "GET", Path: "/offers/{offer_id}", Status: 404,
			Body:         map[string]any{"code": "NOT_FOUND", "message": "offer 1 not found"},
			ExpectValid: true,
		},
		{
			Name: "PATCH /offers/1 200 — смена цены оффера (FR-004, S-10)",
			Method: "PATCH", Path: "/offers/{offer_id}", Status: 200,
			Body:         map[string]any{"offer_id": 1, "product_id": 10, "unit_id": "unit-0", "seller_id": "seller-unit-0", "price": 900, "stock": 5, "category_id": 2},
			ExpectValid: true,
		},
		{
			Name: "PATCH /offers/1 422 — цена 0 (PRICE_GT_ZERO)",
			Method: "PATCH", Path: "/offers/{offer_id}", Status: 422,
			Body:         map[string]any{"code": "PRICE_GT_ZERO", "message": "price: must be > 0"},
			ExpectValid: true,
		},
	})
}

func TestSearchContract(t *testing.T) {
	contracts.Run(t, "specs/openapi.search.yaml", []contracts.Case{
		{
			Name: "GET /health 200 — валидный health-ответ",
			Method: "GET", Path: "/health", Status: 200,
			Body:         map[string]any{"status": "ok"},
			ExpectValid: true,
		},
		{
			Name: "GET /search 200 — выдача (FR-007, S-18)",
			Method: "GET", Path: "/search", Status: 200,
			Body: map[string]any{
				"total": 1, "offset": 0, "limit": 10,
				"items": []map[string]any{
					{"offer_id": 10, "product_id": 1, "unit_id": "u-a", "seller_id": "u-a", "name": "Чайник 1,5 л", "price": 900, "stock": 3, "category_ids": []int{12345}},
				},
				"facets": map[string]any{
					"categories": []map[string]any{{"category_id": 12345, "name": "Посуда", "count": 1}},
				},
			},
			ExpectValid: true,
		},
		{
			Name: "GET /search 422 — неизвестное поле фильтра (UNKNOWN_FILTER, S-20)",
			Method: "GET", Path: "/search", Status: 422,
			Body:         map[string]any{"code": "UNKNOWN_FILTER", "message": "unknown_field"},
			ExpectValid: true,
		},
		{
			Name: "POST /search/admin/backfill 200 — результат backfill (FR-006, S-15)",
			Method: "POST", Path: "/search/admin/backfill", Status: 200,
			Body:         map[string]any{"schema_hash": "h-1", "indexed": 5000, "total": 5000, "status": "complete"},
			ExpectValid: true,
		},
		{
			Name: "POST /search/admin/reindex 202 — reindex начат (FR-011, S-28)",
			Method: "POST", Path: "/search/admin/reindex", Status: 202,
			Body:         map[string]any{"schema_hash": "h-2", "status": "building", "doc_count": 0},
			ExpectValid: true,
		},
		{
			Name: "GET /search/admin/index 200 — статус активного индекса (FR-011, S-28)",
			Method: "GET", Path: "/search/admin/index", Status: 200,
			Body:         map[string]any{"schema_hash": "h-1", "status": "active", "doc_count": 5000},
			ExpectValid: true,
		},
	})
}

// TestNo500ForValidationErrors — BDD-032#S-5 / NFR-003: если операция
// документирует 422 (ошибка валидации), она не должна документировать 500:
// невалидный запрос возвращает конкретный код валидации, а не 500.
func TestNo500ForValidationErrors(t *testing.T) {
	for _, spec := range []string{
		"specs/openapi.pim.yaml",
		"specs/openapi.offers.yaml",
		"specs/openapi.search.yaml",
	} {
		doc := contracts.Load(t, spec)
		for path, item := range doc.Paths.Map() {
			for _, op := range []*openapi3.Operation{item.Get, item.Post, item.Patch, item.Delete} {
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
