# blog-api (versi Go)

Port dari versi Node.js (`../server.js`) ke Go. **Endpoint, kolom, pesan, status, dan header CORS sama persis**: diuji dengan 25 permintaan yang sama ke kedua versi, semua jawaban identik dan file data hasilnya identik byte-per-byte.

Satu file binary, tanpa Node.js, tanpa dependensi (hanya pustaka standar Go). Data awal (`seed.json`) sudah tertanam di dalam binary.

## Unduh binary

Ambil dari halaman **Releases** repo ini:

| VPS | File |
|---|---|
| ARM 64-bit (`uname -m` = `aarch64`), misalnya Ampere, Graviton, Raspberry Pi 4/5 OS 64-bit | `blog-api-linux-arm64` |
| ARM 32-bit (`uname -m` = `armv7l`) | `blog-api-linux-armv7` |

```bash
mkdir -p ~/blog-api && cd ~/blog-api
curl -L -o blog-api https://github.com/funukonta/blog-api/releases/latest/download/blog-api-linux-arm64
chmod +x blog-api
```

## Menjalankan di port 3003 (background)

```bash
cd ~/blog-api
PORT=3003 nohup ./blog-api > blog-api.log 2>&1 &
curl 127.0.0.1:3003/api/posts          # JSON 6 postingan
```

| Kebutuhan | Perintah |
|---|---|
| Lihat log | `tail -f ~/blog-api/blog-api.log` |
| Stop | `pkill -f ./blog-api` (atau `kill $(lsof -ti :3003)`) |
| Kembalikan data ke awal | `cd ~/blog-api && ./blog-api reset` |
| Cadangkan data | salin `~/blog-api/data/posts.json` |

`nohup` tidak menyalakan ulang API jika crash atau VPS restart. Untuk itu pakai systemd:

```bash
sudo useradd --system --home /opt/blog-api blogapi
sudo mkdir -p /opt/blog-api && sudo cp ~/blog-api/blog-api /opt/blog-api/
sudo chown -R blogapi:blogapi /opt/blog-api
sudo cp blog-api.service /etc/systemd/system/      # dari folder go/ di repo ini (PORT=3003)
sudo systemctl daemon-reload && sudo systemctl enable --now blog-api
journalctl -u blog-api -f                          # log
```

## Pengaturan (variabel lingkungan)

| Variabel | Bawaan | Fungsi |
|---|---|---|
| `PORT` | `3000` | Port API |
| `DATA_FILE` | `data/posts.json` di folder tempat binary berada | Lokasi file data |
| `KV_REST_API_URL` + `KV_REST_API_TOKEN` (atau `UPSTASH_REDIS_REST_URL` + `UPSTASH_REDIS_REST_TOKEN`) | kosong | Jika diisi, data disimpan di Upstash Redis, bukan file |

## HTTPS tetap wajib

Blog di Vercel memakai https, jadi browser memblokir `fetch` ke `http://IP-VPS:3003`. Pasang reverse proxy di depan port 3003, misalnya Caddy:

```
api.domainmu.com {
    reverse_proxy localhost:3003
}
```

Buka hanya port 80 & 443 di firewall; port 3003 cukup diakses dari VPS sendiri.

## Endpoint

| Metode | Alamat | Jawaban |
|---|---|---|
| GET | `/api/posts` (opsional `?tag=Ilustrasi`) | `200` + array |
| GET | `/api/posts/:id` | `200` atau `404 {"pesan": ...}` |
| POST | `/api/posts` (JSON: `title`, `tag`, `cover_url` wajib, `content` opsional) | `201` + postingan baru, atau `400` |
| DELETE | `/api/posts/:id` | `200 {"pesan":"Postingan dihapus"}` atau `404` |
| GET | `/health` | `200 {"ok":true}` (tidak dicatat di log) |

Beda kecil dengan versi Node (lebih rapi, bukan perubahan perilaku normal): JSON rusak dijawab `400 "Format JSON tidak valid"` (Node: `500`), body di atas 100 KB dijawab `413`, dan simpan file memakai tulis-sementara-lalu-rename agar file tidak pernah setengah tertulis.

## Build sendiri

Butuh Go 1.22+.

```bash
cd go
go test ./...
./build.sh            # dist/blog-api-linux-arm64, dist/blog-api-linux-armv7, dist/SHA256SUMS
./build.sh amd64      # + dist/blog-api-linux-amd64
```

Diuji: `go test`, uji paritas dengan versi Node, mode Redis (server tiruan REST Upstash), 30 POST paralel (id tetap unik), dan binary `linux-arm64` dijalankan di container Linux aarch64 pada port 3003. Binary `armv7` belum dijalankan di perangkat ARM 32-bit sungguhan.
