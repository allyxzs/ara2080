package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func dictKeys(t *testing.T, lang string) map[string]bool {
	t.Helper()
	start := strings.Index(paginaHTML, `"`+lang+`": {`)
	if start < 0 {
		t.Fatalf("dictionary %s missing", lang)
	}
	rest := paginaHTML[start:]
	end := strings.Index(rest, "}")
	seg := rest[:end]
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`"([a-zA-Z0-9_]+)":`).FindAllStringSubmatch(seg, -1) {
		keys[m[1]] = true
	}
	delete(keys, lang)
	return keys
}

func TestTrilingualUI(t *testing.T) {
	en, pt, es := dictKeys(t, "en"), dictKeys(t, "pt"), dictKeys(t, "es")
	if len(en) < 20 || len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("dictionary sizes en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "ara2080-lang", "localStorage"} {
		if !strings.Contains(paginaHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
}

func TestReadmesLinked(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}

func TestAPI(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":20800`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"name":"t","diameter_m":120,"density_kg_m3":2700,"metal_fraction":0.18,"water_fraction":0.08,"delta_v_km_s":5.2,"price_per_kg_usd":900}`
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/scenario", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"score"`) {
		t.Fatalf("scenario %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/scenario", strings.NewReader(`{"diameter_m":-1}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid should be 400, got %d", rec.Code)
	}
}
