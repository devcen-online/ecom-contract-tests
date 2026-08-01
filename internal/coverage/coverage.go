// Package coverage считает покрытие операций OpenAPI контрактными тестами
// (FR-007, BDD-032#S-11): формирует coverage-report.json с процентом
// покрытия на сервис.
package coverage

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"

	"github.com/getkin/kin-openapi/openapi3"
	"gopkg.in/yaml.v3"
)

// Manifest — манифест покрытия: какие операции каждого сервиса покрыты
// контрактными тестами (поддерживается вручную при добавлении кейсов).
type Manifest struct {
	Services []Service `yaml:"services"`
}

type Service struct {
	Name       string   `yaml:"name"`
	Spec       string   `yaml:"spec"`
	Operations []string `yaml:"operations"`
}

// ReportEntry — строка отчёта по одному сервису.
type ReportEntry struct {
	Service string  `json:"service"`
	Total   int     `json:"total"`
	Covered int     `json:"covered"`
	Percent float64 `json:"percent"`
}

// LoadManifest читает манифест покрытия из YAML.
func LoadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(m.Services) == 0 {
		return nil, fmt.Errorf("no services in %s", path)
	}
	return &m, nil
}

// LoadSpec загружает OpenAPI-спецификацию сервиса.
func LoadSpec(path string) (*openapi3.T, error) {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(path)
	if err != nil {
		return nil, err
	}
	if err := doc.Validate(loader.Context); err != nil {
		return nil, fmt.Errorf("spec %s невалидна: %w", path, err)
	}
	return doc, nil
}

// Build считает покрытие одного сервиса: total — все операции спеки,
// covered — операции из манифеста (каждая должна существовать в спеке).
func Build(doc *openapi3.T, svc Service) (ReportEntry, error) {
	ops := map[string]bool{}
	for path, item := range doc.Paths.Map() {
		for method, op := range map[string]*openapi3.Operation{
			"GET": item.Get, "POST": item.Post, "PUT": item.Put,
			"DELETE": item.Delete, "PATCH": item.Patch, "HEAD": item.Head,
			"OPTIONS": item.Options,
		} {
			if op == nil {
				continue
			}
			ops[method+" "+path] = true
		}
	}

	total := len(ops)
	covered := 0
	for _, name := range svc.Operations {
		if !ops[name] {
			return ReportEntry{}, fmt.Errorf("операция %q из манифеста не найдена в %s", name, svc.Spec)
		}
		covered++
	}

	percent := 0.0
	if total > 0 {
		percent = math.Round(float64(covered)/float64(total)*1000) / 10
	}
	return ReportEntry{Service: svc.Name, Total: total, Covered: covered, Percent: percent}, nil
}

// Report строит полный отчёт по манифесту и записывает его в outPath.
func Report(manifestPath, outPath string) ([]ReportEntry, error) {
	m, err := LoadManifest(manifestPath)
	if err != nil {
		return nil, err
	}
	entries := make([]ReportEntry, 0, len(m.Services))
	for _, svc := range m.Services {
		doc, err := LoadSpec(svc.Spec)
		if err != nil {
			return nil, err
		}
		e, err := Build(doc, svc)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Service < entries[j].Service })

	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return nil, err
	}
	return entries, nil
}
