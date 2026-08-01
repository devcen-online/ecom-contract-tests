// Command coverage — отчёт о покрытии операций OpenAPI контрактными тестами
// (FR-007, BDD-032#S-11).
//
//	coverage -manifest coverage.yml -out coverage-report.json
//
// Читает манифест покрытия (операции, покрытые тестами, на сервис), считает
// total/covered/percent по каждой OpenAPI-спеке и пишет coverage-report.json.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/devcen-online/ecom-contract-tests/internal/coverage"
)

func main() {
	var manifestPath, outPath string
	flag.StringVar(&manifestPath, "manifest", "coverage.yml", "путь к манифесту покрытия")
	flag.StringVar(&outPath, "out", "coverage-report.json", "путь к отчёту")
	flag.Parse()

	entries, err := coverage.Report(manifestPath, outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	for _, e := range entries {
		fmt.Printf("%s: %d/%d операций покрыто (%.1f%%)\n", e.Service, e.Covered, e.Total, e.Percent)
	}
	fmt.Printf("report: %s\n", outPath)
}
