package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Penyimpanan: tempat membaca & menulis daftar postingan.
// - Ada variabel Upstash Redis? Simpan di Redis (lewat REST API).
// - Tidak ada? Simpan di file JSON (bawaan: data/posts.json di sebelah binary).
type Penyimpanan interface {
	Baca() ([]Post, error)
	Simpan([]Post) error
	Lokasi() string
}

func pilihPenyimpanan() Penyimpanan {
	url := envPertama("KV_REST_API_URL", "UPSTASH_REDIS_REST_URL")
	token := envPertama("KV_REST_API_TOKEN", "UPSTASH_REDIS_REST_TOKEN")
	if url != "" && token != "" {
		return &redisStore{url: url, token: token, kunci: "blog-api:posts",
			klien: &http.Client{Timeout: 10 * time.Second}}
	}
	return &fileStore{path: lokasiFile()}
}

func envPertama(nama ...string) string {
	for _, n := range nama {
		if v := os.Getenv(n); v != "" {
			return v
		}
	}
	return ""
}

// DATA_FILE jika diisi; jika tidak, data/posts.json di folder tempat binary berada.
func lokasiFile() string {
	if p := os.Getenv("DATA_FILE"); p != "" {
		return p
	}
	exe, err := os.Executable()
	if err != nil {
		return filepath.Join("data", "posts.json")
	}
	if nyata, err := filepath.EvalSymlinks(exe); err == nil {
		exe = nyata
	}
	return filepath.Join(filepath.Dir(exe), "data", "posts.json")
}

// keJSON: seperti JSON.stringify di Node (tanpa mengubah <, >, & menjadi \u003c dst).
func keJSON(v any, indent bool) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if indent {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// ---------- File ----------

type fileStore struct {
	path string
}

func (f *fileStore) Lokasi() string { return "file " + f.path }

func (f *fileStore) Baca() ([]Post, error) {
	isi, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		awal := salinSeed()
		if err := f.Simpan(awal); err != nil {
			return nil, err
		}
		return awal, nil
	}
	if err != nil {
		return nil, err
	}
	var posts []Post
	if err := json.Unmarshal(isi, &posts); err != nil {
		return nil, fmt.Errorf("isi %s rusak: %w", f.path, err)
	}
	return posts, nil
}

// Simpan: tulis ke file sementara lalu rename, agar file tidak pernah setengah tertulis.
func (f *fileStore) Simpan(posts []Post) error {
	isi, err := keJSON(posts, true)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}
	sementara := f.path + ".tmp"
	if err := os.WriteFile(sementara, isi, 0o644); err != nil {
		return err
	}
	return os.Rename(sementara, f.path)
}

// ---------- Upstash Redis (REST API) ----------

type redisStore struct {
	url, token, kunci string
	klien             *http.Client
}

func (r *redisStore) Lokasi() string { return "Upstash Redis" }

// perintah mengirim satu perintah Redis, contoh: ["GET", "kunci"].
func (r *redisStore) perintah(args ...string) (any, error) {
	body, _ := json.Marshal(args)
	req, err := http.NewRequest(http.MethodPost, r.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+r.token)
	res, err := r.klien.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var hasil struct {
		Result any    `json:"result"`
		Error  string `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&hasil); err != nil {
		return nil, fmt.Errorf("Redis: jawaban tidak terbaca (status %d)", res.StatusCode)
	}
	if res.StatusCode >= 300 || hasil.Error != "" {
		pesan := hasil.Error
		if pesan == "" {
			pesan = res.Status
		}
		return nil, errors.New("Redis: " + pesan)
	}
	return hasil.Result, nil
}

func (r *redisStore) Baca() ([]Post, error) {
	hasil, err := r.perintah("GET", r.kunci)
	if err != nil {
		return nil, err
	}
	if hasil == nil {
		awal := salinSeed()
		if err := r.Simpan(awal); err != nil {
			return nil, err
		}
		return awal, nil
	}
	teks, ok := hasil.(string)
	if !ok {
		return nil, errors.New("Redis: isi kunci bukan teks")
	}
	var posts []Post
	if err := json.Unmarshal([]byte(teks), &posts); err != nil {
		return nil, err
	}
	return posts, nil
}

func (r *redisStore) Simpan(posts []Post) error {
	isi, err := keJSON(posts, false)
	if err != nil {
		return err
	}
	_, err = r.perintah("SET", r.kunci, string(isi))
	return err
}
