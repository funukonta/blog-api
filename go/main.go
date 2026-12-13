// blog-api (versi Go): API blog yang sama persis dengan versi Node.js (server.js).
//
// Jalankan:   PORT=3003 ./blog-api
// Reset data: ./blog-api reset
//
// Endpoint:
//
//	GET    /api/posts          semua postingan (opsional ?tag=Ilustrasi)
//	GET    /api/posts/:id      satu postingan, 404 jika tidak ada
//	POST   /api/posts          terbitkan (title, tag, cover_url wajib), 201
//	DELETE /api/posts/:id      hapus, 404 jika tidak ada
//	GET    /health             cek kesehatan (tidak dicatat di log)
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"mime"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed data/seed.json
var seedJSON []byte

var tagValid = []string{"Inspirasi", "Ilustrasi", "Daily"}

// Urutan field = urutan kolom di JSON (sama dengan versi Node).
type Post struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Tag       string `json:"tag"`
	CoverURL  string `json:"cover_url"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

func salinSeed() []Post {
	var posts []Post
	if err := json.Unmarshal(seedJSON, &posts); err != nil {
		panic("seed.json rusak: " + err.Error())
	}
	return posts
}

type server struct {
	simpan Penyimpanan
	mu     sync.Mutex // baca-ubah-tulis tidak boleh bertabrakan
}

func main() {
	log.SetFlags(0)
	s := &server{simpan: pilihPenyimpanan()}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "reset":
			if err := s.simpan.Simpan(salinSeed()); err != nil {
				log.Fatal("Gagal reset: ", err)
			}
			fmt.Println("Data dikembalikan ke isi awal (" + s.simpan.Lokasi() + ").")
			return
		case "-h", "--help", "help":
			fmt.Println("Pemakaian:\n  PORT=3003 ./blog-api     nyalakan API (bawaan port 3000)\n  ./blog-api reset         kembalikan data ke isi awal")
			return
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("GAGAL: port " + port + " sudah dipakai program lain.")
		os.Exit(1)
	}
	fmt.Println("blog-api jalan di http://localhost:" + port)
	fmt.Println("Penyimpanan: " + s.simpan.Lokasi())

	srv := &http.Server{
		Handler:           s,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	log.Fatal(srv.Serve(ln))
}

// ServeHTTP: CORS + log + routing (alamat tak dikenal & metode lain = 404 JSON, seperti Express).
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if v := recover(); v != nil {
			log.Println("PANIC:", v)
			s.gagal(w, fmt.Errorf("%v", v))
		}
	}()

	jalur := r.URL.Path
	if len(jalur) > 1 {
		jalur = strings.TrimRight(jalur, "/")
	}

	if jalur == "/health" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		kirim(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}

	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Headers", "Content-Type")
	h.Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	fmt.Println(r.Method, r.URL.RequestURI())

	baca := r.Method == http.MethodGet || r.Method == http.MethodHead
	switch {
	case jalur == "/api/posts" && baca:
		s.daftar(w, r)
		return
	case jalur == "/api/posts" && r.Method == http.MethodPost:
		s.terbitkan(w, r)
		return
	case strings.HasPrefix(jalur, "/api/posts/") && !strings.Contains(jalur[len("/api/posts/"):], "/"):
		id := jalur[len("/api/posts/"):]
		if baca {
			s.satu(w, id)
			return
		}
		if r.Method == http.MethodDelete {
			s.hapus(w, id)
			return
		}
	}
	kirim(w, http.StatusNotFound, pesan("Alamat API tidak ditemukan. Cek README.md"))
}

// GET /api/posts  (opsional: ?tag=Ilustrasi)
func (s *server) daftar(w http.ResponseWriter, r *http.Request) {
	posts, err := s.simpan.Baca()
	if err != nil {
		s.gagal(w, err)
		return
	}
	if tag := r.URL.Query().Get("tag"); tag != "" {
		hasil := []Post{}
		for _, p := range posts {
			if p.Tag == tag {
				hasil = append(hasil, p)
			}
		}
		posts = hasil
	}
	if posts == nil {
		posts = []Post{}
	}
	kirim(w, http.StatusOK, posts)
}

// GET /api/posts/:id
func (s *server) satu(w http.ResponseWriter, idTeks string) {
	posts, err := s.simpan.Baca()
	if err != nil {
		s.gagal(w, err)
		return
	}
	if id, ok := keID(idTeks); ok {
		for _, p := range posts {
			if p.ID == id {
				kirim(w, http.StatusOK, p)
				return
			}
		}
	}
	kirim(w, http.StatusNotFound, pesan("Postingan tidak ditemukan"))
}

// POST /api/posts
func (s *server) terbitkan(w http.ResponseWriter, r *http.Request) {
	data, status, err := bacaBody(w, r)
	if err != nil {
		kirim(w, status, pesan(err.Error()))
		return
	}
	if !terisi(data["title"]) || !terisi(data["tag"]) || !terisi(data["cover_url"]) {
		kirim(w, http.StatusBadRequest, pesan("title, tag, dan cover_url wajib diisi"))
		return
	}
	tag, _ := data["tag"].(string)
	if !tagBoleh(tag) {
		kirim(w, http.StatusBadRequest, pesan("tag harus salah satu dari: "+strings.Join(tagValid, ", ")))
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	posts, err := s.simpan.Baca()
	if err != nil {
		s.gagal(w, err)
		return
	}
	idTerbesar := 0
	for _, p := range posts {
		if p.ID > idTerbesar {
			idTerbesar = p.ID
		}
	}
	isi := ""
	if terisi(data["content"]) {
		isi = keTeks(data["content"])
	}
	baru := Post{
		ID:        idTerbesar + 1,
		Title:     keTeks(data["title"]),
		Tag:       tag,
		CoverURL:  keTeks(data["cover_url"]),
		Content:   isi,
		CreatedAt: time.Now().UTC().Format("2006-01-02"),
	}
	posts = append([]Post{baru}, posts...)
	if err := s.simpan.Simpan(posts); err != nil {
		s.gagal(w, err)
		return
	}
	kirim(w, http.StatusCreated, baru)
}

// DELETE /api/posts/:id
func (s *server) hapus(w http.ResponseWriter, idTeks string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	posts, err := s.simpan.Baca()
	if err != nil {
		s.gagal(w, err)
		return
	}
	id, ok := keID(idTeks)
	sisa := make([]Post, 0, len(posts))
	for _, p := range posts {
		if !ok || p.ID != id {
			sisa = append(sisa, p)
		}
	}
	if len(sisa) == len(posts) {
		kirim(w, http.StatusNotFound, pesan("Postingan tidak ditemukan"))
		return
	}
	if err := s.simpan.Simpan(sisa); err != nil {
		s.gagal(w, err)
		return
	}
	kirim(w, http.StatusOK, pesan("Postingan dihapus"))
}

// ---------- Bantuan ----------

func pesan(teks string) map[string]string { return map[string]string{"pesan": teks} }

func kirim(w http.ResponseWriter, status int, v any) {
	isi, err := keJSON(v, false)
	if err != nil {
		status, isi = http.StatusInternalServerError, []byte(`{"pesan":"Server sedang bermasalah. Coba lagi sebentar."}`)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(isi)
}

func (s *server) gagal(w http.ResponseWriter, err error) {
	log.Println("ERROR:", err)
	kirim(w, http.StatusInternalServerError, pesan("Server sedang bermasalah. Coba lagi sebentar."))
}

// bacaBody: seperti express.json(): hanya membaca body ber-Content-Type JSON, maks 100 KB.
func bacaBody(w http.ResponseWriter, r *http.Request) (map[string]any, int, error) {
	data := map[string]any{}
	jenis, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if jenis != "application/json" && !strings.HasSuffix(jenis, "+json") {
		return data, 0, nil
	}
	isi, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 100<<10))
	if err != nil {
		var terlalu *http.MaxBytesError
		if errors.As(err, &terlalu) {
			return nil, http.StatusRequestEntityTooLarge, errors.New("Isi permintaan terlalu besar (maks 100 KB)")
		}
		return nil, http.StatusBadRequest, errors.New("Isi permintaan tidak terbaca")
	}
	if len(strings.TrimSpace(string(isi))) == 0 {
		return data, 0, nil
	}
	var mentah any
	if err := json.Unmarshal(isi, &mentah); err != nil {
		return nil, http.StatusBadRequest, errors.New("Format JSON tidak valid")
	}
	if obj, ok := mentah.(map[string]any); ok {
		return obj, 0, nil
	}
	return data, 0, nil
}

// terisi: aturan "truthy" JavaScript (null, "", 0, false = kosong).
func terisi(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case string:
		return x != ""
	case bool:
		return x
	case float64:
		return x != 0 && !math.IsNaN(x)
	default:
		return true
	}
}

// keTeks: seperti String(nilai) di JavaScript untuk nilai dari JSON.
func keTeks(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	case nil:
		return "null"
	case []any:
		bagian := make([]string, len(x))
		for i, e := range x {
			if e != nil {
				bagian[i] = keTeks(e)
			}
		}
		return strings.Join(bagian, ",")
	default:
		return "[object Object]"
	}
}

func tagBoleh(tag string) bool {
	for _, t := range tagValid {
		if t == tag {
			return true
		}
	}
	return false
}

// keID: seperti Number(teks) untuk id bulat; teks lain = tidak ada postingan.
func keID(teks string) (int, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(teks), 64)
	if err != nil || f != math.Trunc(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return int(f), true
}
