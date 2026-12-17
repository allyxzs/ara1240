package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthDemoReviewPage(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara1240" || health["porta"] != float64(12400) {
		t.Fatalf("health %+v", health)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var demo map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if demo["input"] == nil || demo["result"] == nil {
		t.Fatalf("demo %+v", demo)
	}
	resp, _ = http.Post(srv.URL+"/api/review", "application/json",
		strings.NewReader(`{"budget":1000,"requests":[{"item":"A","supplier":"S","quantity":2,"unitPrice":10,"referencePrice":12,"leadDays":2,"urgency":1,"category":"Parts"}]}`))
	if resp.StatusCode != 200 {
		t.Fatalf("review status %d", resp.StatusCode)
	}
	resp.Body.Close()
	resp, _ = http.Post(srv.URL+"/api/review", "application/json", strings.NewReader("{bad"))
	if resp.StatusCode != 400 {
		t.Fatalf("bad json status %d", resp.StatusCode)
	}
	resp.Body.Close()
	resp, _ = http.Get(srv.URL + "/")
	body := make([]byte, 200000)
	n, _ := resp.Body.Read(body)
	resp.Body.Close()
	if !strings.Contains(string(body[:n]), `data-lang="es"`) {
		t.Fatal("page missing selector")
	}
}
func TestI18nSameKeysAndPageContract(t *testing.T) {
	en := DICIONARIOS["en"]
	for _, lang := range []string{"pt", "es"} {
		if len(DICIONARIOS[lang]) != len(en) {
			t.Fatalf("%s key count", lang)
		}
		for k, v := range en {
			if v == "" || DICIONARIOS[lang][k] == "" {
				t.Fatalf("empty %s.%s", lang, k)
			}
		}
	}
	html := PaginaHTML()
	for _, l := range []string{"en", "pt", "es"} {
		if !strings.Contains(html, `data-lang="`+l+`"`) {
			t.Fatalf("selector %s", l)
		}
	}
	if !strings.Contains(html, `localStorage.getItem("ara1240-lang") || "en"`) ||
		!strings.Contains(html, `localStorage.setItem("ara1240-lang"`) ||
		!strings.Contains(html, `<html lang="en">`) {
		t.Fatal("localStorage/EN default contract")
	}
	if strings.Contains(html, "https://") {
		t.Fatal("external resource/CDN")
	}
}
func TestReadmesLinkEachOther(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		head := string(data)
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, other := range files {
			if other != f && !strings.Contains(head, other) {
				t.Fatalf("%s must link %s", f, other)
			}
		}
		if !strings.Contains(string(data), "assets/demo.gif") || !strings.Contains(string(data), "127.0.0.1:12400") {
			t.Fatalf("%s assets/port", f)
		}
	}
}
