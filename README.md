# blog-api-online (untuk trainer)

Bisa dipasang di **Vercel + Upstash Redis**, di **VPS dengan Docker** (paling ringkas), atau di **VPS tanpa Docker** (systemd).

**Ada juga versi Go** di folder [`go/`](go/): satu binary tanpa Node.js (Linux ARM64/ARMv7), perilaku sama persis. Unduh dari halaman Releases; cara jalan di [`go/README.md`](go/README.md).

`blog-api` versi online untuk Pertemuan 9. **Endpoint, kolom, dan pesan error sama persis** dengan `modul8/blog-api`, jadi kode trainee tidak perlu diubah selain alamat API.

Bedanya hanya tempat menyimpan:

| Di mana | Penyimpanan | Permanen? |
|---|---|---|
| Laptop (`npm start`) | file `data/posts.json` | Ya, di laptop |
| Vercel | Upstash Redis (database gratis lewat Vercel) | **Ya**, tidak hilang saat server diam |

Vercel tidak bisa menulis file, karena itu database wajib. Tanpa database, API membalas `500` dengan pesan "Database belum disambungkan".

## File yang diunggah

Isi folder ini, **bukan foldernya**. `server.js` harus berada di akar (root) project:

```
(akar repo / project Vercel)
├── server.js
├── penyimpanan.js
├── reset.js
├── package.json
├── package-lock.json
├── README.md
├── .gitignore / .vercelignore   (tersembunyi di Finder: Cmd + Shift + .)
└── data/
    └── seed.json
```

Jangan ikut: `node_modules/`, `data/posts.json`, `.env`.

## Pasang di Vercel (sekali, ±15 menit)

Pilih salah satu cara unggah:

- **Cara cepat, tanpa GitHub:** terminal di folder ini &rarr; `npx vercel --prod` (login, lalu Enter untuk jawaban bawaan). `.vercelignore` memastikan `node_modules` tidak ikut. Lanjut ke langkah 3.
- **Lewat GitHub:** buat repo (boleh private), klik "uploading an existing file", seret **isi** folder ini (pilih semua kecuali `node_modules`). Lalu langkah 1&ndash;2.

1. **Repo:** jika yang terunggah malah foldernya (`blog-api-online/server.js`), atur Vercel &rarr; Settings &rarr; Root Directory = `blog-api-online`.
2. **Project:** vercel.com &rarr; Add New &rarr; Project &rarr; import repo itu. Framework terdeteksi sebagai **Express**, tidak perlu mengubah pengaturan &rarr; Deploy.
3. **Database:** di project &rarr; tab **Storage** &rarr; Create Database &rarr; **Upstash** (Redis) &rarr; paket **Free** &rarr; sambungkan ke project ini. Vercel otomatis menambah variabel `KV_REST_API_URL` dan `KV_REST_API_TOKEN`.
   **Diminta kartu kredit?** Lewati Storage Vercel, buat langsung di Upstash (paket Free tanpa kartu): console.upstash.com &rarr; Create Database &rarr; Redis, Free &rarr; salin `UPSTASH_REDIS_REST_URL` dan `UPSTASH_REDIS_REST_TOKEN` dari bagian REST API &rarr; Vercel project backend &rarr; Settings &rarr; Environment Variables &rarr; tambahkan keduanya. Kode membaca nama `KV_REST_API_*` maupun `UPSTASH_REDIS_REST_*`.
4. **Redeploy:** tab Deployments &rarr; deploy terakhir &rarr; Redeploy, atau `npx vercel --prod` lagi (variabel baru hanya terbaca setelah deploy ulang).
5. **Cek:** buka `https://NAMA-PROJECT.vercel.app/api/posts` &rarr; JSON 6 postingan. Pertama kali dibuka, API mengisi database dari `data/seed.json`.

**Alamat untuk trainee = domain produksi yang pendek** (`NAMA-PROJECT.vercel.app`, lihat Settings &rarr; Domains). Jangan bagikan link panjang per deploy (`NAMA-PROJECT-abc123-akunmu.vercel.app`): link itu dikunci Deployment Protection dan meminta login Vercel, sehingga `fetch` dari blog trainee gagal.

## VPS dengan Docker (disarankan untuk VPS)

Data disimpan di volume Docker `blog-api-data` (`/data/posts.json` di dalam container), jadi tidak hilang saat container diganti atau di-update. Container berjalan sebagai user `node` (bukan root) dan punya healthcheck ke `/health`.

**Pilihan 1: VPS sudah punya Nginx/Caddy sendiri**

```bash
git clone https://github.com/funukonta/blog-api.git && cd blog-api
docker compose up -d --build
curl 127.0.0.1:3000/api/posts        # JSON 6 postingan
```

API hanya terbuka di `127.0.0.1:3000`. Arahkan reverse proxy yang sudah ada ke alamat itu (wajib HTTPS, lihat di bawah).

**Pilihan 2: API + HTTPS otomatis sekaligus (Caddy dalam container)**

Port 80 & 443 di VPS harus kosong, dan A record domain menunjuk ke IP VPS.

```bash
cp .env.example .env                  # isi API_DOMAIN=api.domainmu.com
docker compose --profile https up -d --build
```

Cek dari laptop: `https://api.domainmu.com/api/posts`.

| Kebutuhan | Perintah (di folder repo) |
|---|---|
| Lihat log permintaan | `docker compose logs -f blog-api` |
| Update kode | `git pull && docker compose up -d --build` (tambah `--profile https` jika pakai Caddy) |
| Kembalikan data ke awal | `docker compose exec blog-api node reset.js` |
| Cadangkan data | `docker compose cp blog-api:/data/posts.json ./posts-backup.json` |
| Hapus semua termasuk data | `docker compose down -v` |

Diuji lokal dengan Docker: build, GET/POST, data tetap ada setelah container dibuat ulang, user non-root, reset, status `healthy`, dan konfigurasi Caddy valid. HTTPS sungguhan baru bisa diuji di VPS dengan domain.

## VPS tanpa Docker (systemd)

Tanpa Redis: di VPS, file bisa ditulis, jadi API memakai `data/posts.json` (permanen selama disk VPS ada). Contoh untuk Ubuntu/Debian; file siap pakai di folder `vps/`.

**Wajib HTTPS.** Blog trainee di Vercel memakai https; browser memblokir `fetch` ke `http://IP:3000` (*mixed content*). Siapkan subdomain, misalnya `api.domainmu.com`, dengan A record ke IP VPS. Tidak punya domain? `IP-VPS-PAKAI-STRIP.sslip.io` (contoh `203-0-113-5.sslip.io`) juga bisa dipakai Caddy.

```bash
# 1. Node.js (lewati jika sudah ada). `which node` harus sama dengan ExecStart di blog-api.service
curl -fsSL https://deb.nodesource.com/setup_22.x | sudo bash - && sudo apt install -y nodejs

# 2. Salin kode dari laptop (isi folder ini, tanpa node_modules)
rsync -av --exclude node_modules --exclude data/posts.json ./ user@VPS:/tmp/blog-api/
# di VPS:
sudo useradd --system --home /opt/blog-api blogapi
sudo mkdir -p /opt/blog-api && sudo cp -r /tmp/blog-api/. /opt/blog-api/
cd /opt/blog-api && sudo npm ci --omit=dev
sudo chown -R blogapi:blogapi /opt/blog-api      # agar data/posts.json bisa ditulis

# 3. Jalankan sebagai service (hidup lagi otomatis saat crash / VPS restart)
sudo cp vps/blog-api.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now blog-api
curl localhost:3000/api/posts                     # JSON 6 postingan

# 4. HTTPS dengan Caddy (cara install: caddyserver.com/docs/install)
sudo cp vps/Caddyfile /etc/caddy/Caddyfile        # ganti dulu api.domainmu.com
sudo systemctl reload caddy

# 5. Firewall: buka SSH, 80, 443 saja (port 3000 tertutup dari luar)
sudo ufw allow OpenSSH && sudo ufw allow 80 && sudo ufw allow 443 && sudo ufw enable
```

Cek dari laptop: `https://api.domainmu.com/api/posts`. Alamat ini yang ditulis trainee di `config.js` (Step 4).

| Kebutuhan | Perintah di VPS |
|---|---|
| Lihat log permintaan | `journalctl -u blog-api -f` |
| Restart setelah update kode | `sudo systemctl restart blog-api` |
| Kembalikan data ke awal | `cd /opt/blog-api && sudo -u blogapi npm run reset` |
| Cadangkan data | salin `/opt/blog-api/data/posts.json` |

Sudah pakai Nginx? Ganti langkah 4 dengan `proxy_pass http://localhost:3000;` lalu `certbot --nginx -d api.domainmu.com`.

## Mengembalikan data ke awal (Vercel)

```bash
npx vercel link            # sekali, pilih project ini
npx vercel env pull .env   # ambil variabel database
node --env-file=.env reset.js
```

Tanpa `.env`, `npm run reset` hanya mengembalikan file di laptop.

## Catatan

- Siapa pun yang tahu alamat API bisa menulis & menghapus (sama seperti `blog-api` P8). Cukup untuk latihan; reset jika perlu.
- Kuota Upstash Free jauh di atas kebutuhan satu blog latihan. Cek angka terbarunya di dashboard Upstash jika dipakai lebih luas.
- Diuji lokal: mode file dan mode Redis (lewat server tiruan REST Upstash), termasuk 400/404/OPTIONS, token salah, dan mode Vercel tanpa database. Belum diuji di Vercel sungguhan: lakukan langkah di atas sekali sebelum kelas.
