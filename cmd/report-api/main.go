package main

import (
	"log"
	"net/http"

	"github.com/zzvv/report-retention/internal/report"
)

func main() {
	service := report.NewService(report.NewStore(), report.OSReader{})
	log.Fatal(http.ListenAndServe(":8080", report.NewHandler(service)))
}
