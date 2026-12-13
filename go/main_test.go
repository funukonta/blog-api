package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func serverUji(t *testing.T) *server {
	t.Helper()
	return &server{simpan: &fileStore{path: filepath.Join(t.TempDir(), "posts.json")}}
}

func minta(s *server, metode, jalur, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metode, jalur, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func TestAlurLengkap(t *testing.T) {
	s := serverUji(t)

	rec := minta(s, "GET", "/api/posts", "")
	var posts []Post
	json.Unmarshal(rec.Body.Bytes(), &posts)
	if rec.Code != 200 || len(posts) != 6 {
		t.Fatalf("GET awal: %d, %d postingan", rec.Code, len(posts))
	}

	if rec := minta(s, "GET", "/api/posts?tag=Daily", ""); !strings.Contains(rec.Body.String(), `"tag":"Daily"`) {
		t.Fatalf("filter tag: %s", rec.Body)
	}

	rec = minta(s, "POST", "/api/posts", `{"title":"Baru","tag":"Daily","cover_url":"img/a.png"}`)
	var baru Post
	json.Unmarshal(rec.Body.Bytes(), &baru)
	if rec.Code != 201 || baru.ID != 7 || baru.Content != "" {
		t.Fatalf("POST: %d %+v", rec.Code, baru)
	}

	if rec := minta(s, "GET", "/api/posts/7", ""); rec.Code != 200 {
		t.Fatalf("GET 7: %d", rec.Code)
	}
	if rec := minta(s, "DELETE", "/api/posts/7", ""); rec.Code != 200 {
		t.Fatalf("DELETE 7: %d", rec.Code)
	}
	if rec := minta(s, "GET", "/api/posts/7", ""); rec.Code != 404 {
		t.Fatalf("GET 7 setelah hapus: %d", rec.Code)
	}
}

func TestValidasi(t *testing.T) {
	s := serverUji(t)
	kasus := []struct {
		nama, body string
		status     int
		pesan      string
	}{
		{"kosong", `{}`, 400, "wajib diisi"},
		{"title kosong", `{"title":"","tag":"Daily","cover_url":"x"}`, 400, "wajib diisi"},
		{"tag salah", `{"title":"a","tag":"Lain","cover_url":"x"}`, 400, "tag harus"},
		{"json rusak", `{"title":`, 400, "tidak valid"},
		{"title angka", `{"title":123,"tag":"Daily","cover_url":"x"}`, 201, `"title":"123"`},
	}
	for _, k := range kasus {
		rec := minta(s, "POST", "/api/posts", k.body)
		if rec.Code != k.status || !strings.Contains(rec.Body.String(), k.pesan) {
			t.Errorf("%s: %d %s", k.nama, rec.Code, rec.Body)
		}
	}
}

func TestCORSDanAlamatLain(t *testing.T) {
	s := serverUji(t)
	rec := minta(s, "OPTIONS", "/api/posts", "")
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("OPTIONS: %d %v", rec.Code, rec.Header())
	}
	for _, j := range []string{"/", "/api/lain", "/api/posts/1/2"} {
		if rec := minta(s, "GET", j, ""); rec.Code != 404 || !strings.Contains(rec.Body.String(), "Alamat API") {
			t.Errorf("%s: %d %s", j, rec.Code, rec.Body)
		}
	}
	if rec := minta(s, "PUT", "/api/posts/5", `{}`); rec.Code != 404 {
		t.Errorf("PUT: %d", rec.Code)
	}
}

func TestKeTeksSepertiJavaScript(t *testing.T) {
	kasus := map[string]any{"abc": "abc", "123": float64(123), "1.5": 1.5, "true": true, "1,2": []any{float64(1), float64(2)}}
	for harap, v := range kasus {
		if hasil := keTeks(v); hasil != harap {
			t.Errorf("keTeks(%v) = %q, harap %q", v, hasil, harap)
		}
	}
}
