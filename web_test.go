package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	mux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if !strings.Contains(rec.Body.String(), `"porta":17720`) {
		t.Fatal(rec.Body.String())
	}
}
func TestDemoAndAnalyzeAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	mux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "long blues") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := strings.NewReader(`{"drills":[{"name":"x","made":1,"total":2,"cut_angle":10}],"breaks":[40]}`)
	mux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", body))
	if !strings.Contains(rec.Body.String(), `"break_max":40`) {
		t.Fatal(rec.Body.String())
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "<svg") {
		t.Fatal("grafico")
	}
}
