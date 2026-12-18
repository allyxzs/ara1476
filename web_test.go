package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != true || body["agente"] != "ara1476" || body["porta"] != float64(14760) {
		t.Errorf("unexpected health body: %v", body)
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("demo status = %d", rec.Code)
	}
	var m MapResult
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m.Summary.Count != 8 || m.R0Kpc != 8.2 {
		t.Errorf("unexpected demo: count %d R0 %v", m.Summary.Count, m.R0Kpc)
	}
}

func TestMapEndpoint(t *testing.T) {
	payload := `{"points":[{"name":"Test","l_deg":180,"b_deg":0,"dist_kpc":1.8}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/map", strings.NewReader(payload))
	handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("map status = %d: %s", rec.Code, rec.Body.String())
	}
	var m MapResult
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	// Anticentre: R = 8.2 + 1.8 = 10.0 kpc → Perseus band.
	if len(m.Results) != 1 || m.Results[0].RKpc != 10 || m.Results[0].ArmKey != "perseus" {
		t.Errorf("unexpected map result: %+v", m.Results)
	}
	// Invalid point is rejected, GET is not allowed.
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/map",
		strings.NewReader(`{"points":[{"name":"X","l_deg":0,"b_deg":99,"dist_kpc":1}]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invalid point status = %d, want 400", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/map", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/map status = %d, want 405", rec.Code)
	}
}

func TestPageTrilingual(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("page status = %d", rec.Code)
	}
	html := rec.Body.String()
	for _, want := range []string{
		`lang="en"`, `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"ara1476-lang", "localStorage", "#c084fc", "<canvas",
		"Milky Way Mapper", "Mapeador da Via Láctea", "Cartógrafo de la Vía Láctea",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page missing %q", want)
		}
	}
	if strings.Contains(html, "http://") && !strings.Contains(html, "127.0.0.1") {
		t.Error("page should not reference external resources")
	}
	if strings.Contains(html, "https://") {
		t.Error("page must not load anything from a CDN")
	}
}

// i18nKeys extracts the key set of one dictionary (en/pt/es) from pageHTML.
func i18nKeys(t *testing.T, lang string) []string {
	t.Helper()
	start := strings.Index(pageHTML, "\n"+lang+":{")
	if start < 0 {
		t.Fatalf("dictionary %q not found", lang)
	}
	rest := pageHTML[start:]
	end := strings.Index(rest, "}")
	if end < 0 {
		t.Fatalf("dictionary %q not closed", lang)
	}
	re := regexp.MustCompile(`([A-Za-z_][A-Za-z0-9_]*):"`)
	var keys []string
	for _, m := range re.FindAllStringSubmatch(rest[:end], -1) {
		keys = append(keys, m[1])
	}
	sort.Strings(keys)
	return keys
}

func TestI18nKeyParity(t *testing.T) {
	en := i18nKeys(t, "en")
	if len(en) < 25 {
		t.Fatalf("en dictionary suspiciously small: %d keys", len(en))
	}
	for _, lang := range []string{"pt", "es"} {
		keys := i18nKeys(t, lang)
		if strings.Join(keys, ",") != strings.Join(en, ",") {
			t.Errorf("%s keys differ from en:\n en=%v\n %s=%v", lang, en, lang, keys)
		}
	}
	// Every arm key produced by the core has a translation.
	for _, key := range []string{"bar", "norma", "scutum", "sagittarius", "orion", "perseus", "outer"} {
		found := false
		for _, k := range en {
			if k == "arm_"+key {
				found = true
			}
		}
		if !found {
			t.Errorf("missing i18n key arm_%s", key)
		}
	}
}

func TestReadmesExistAndLink(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/logo.svg", "assets/print.png", "assets/grafico.svg"} {
		if !strings.Contains(string(en), link) {
			t.Errorf("README.md missing link to %s", link)
		}
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "README.md") {
			t.Errorf("%s does not link back to README.md", f)
		}
	}
}
