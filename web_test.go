package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1296"`) ||
		!strings.Contains(rec.Body.String(), `"porta":12960`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndDiagnose(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Corner Bakery") ||
		!strings.Contains(rec.Body.String(), "bottlenecks") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"shops":[{"name":"Loja X","monthly_revenue":20000,"gross_margin_pct":25,"fixed_costs":7000,"visitors_month":4000,"conversion_pct":15,"avg_ticket":33.3,"stock_days":80,"stockout_pct":10,"checkout_wait_min":9,"staff":3,"return_pct":5,"repeat_pct":18}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/diagnose", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Loja X") ||
		!strings.Contains(rec.Body.String(), "estimated_gain_month") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/diagnose", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/diagnose", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET diagnose should 405")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1296") {
		t.Fatal("page")
	}
}
