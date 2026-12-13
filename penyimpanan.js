// Tempat menyimpan postingan.
// - Ada variabel database (Vercel + Upstash Redis)? Simpan di Redis, permanen.
// - Tidak ada (laptop, VPS, Docker)? Simpan di file. Bawaan: data/posts.json,
//   bisa dipindah dengan variabel DATA_FILE (Docker: /data/posts.json di volume).

const fs = require("fs");
const path = require("path");
const SEED = require("./data/seed.json");

const REDIS_URL = process.env.KV_REST_API_URL || process.env.UPSTASH_REDIS_REST_URL;
const REDIS_TOKEN = process.env.KV_REST_API_TOKEN || process.env.UPSTASH_REDIS_REST_TOKEN;
const PAKAI_REDIS = Boolean(REDIS_URL && REDIS_TOKEN);
const KUNCI = "blog-api:posts";
const FILE = process.env.DATA_FILE || path.join(__dirname, "data", "posts.json");

function salinSeed() {
  return JSON.parse(JSON.stringify(SEED));
}

// Kirim satu perintah ke Upstash Redis lewat REST API, contoh: ["GET", "kunci"]
async function redis(perintah) {
  const respon = await fetch(REDIS_URL, {
    method: "POST",
    headers: { Authorization: "Bearer " + REDIS_TOKEN },
    body: JSON.stringify(perintah)
  });
  const hasil = await respon.json();
  if (!respon.ok || hasil.error) {
    throw new Error("Redis: " + (hasil.error || respon.status));
  }
  return hasil.result;
}

async function bacaPosts() {
  if (PAKAI_REDIS) {
    const teks = await redis(["GET", KUNCI]);
    if (teks === null) {
      const awal = salinSeed();
      await simpanPosts(awal);
      return awal;
    }
    return JSON.parse(teks);
  }
  if (!fs.existsSync(FILE)) {
    fs.mkdirSync(path.dirname(FILE), { recursive: true });
    fs.writeFileSync(FILE, JSON.stringify(SEED, null, 2));
  }
  return JSON.parse(fs.readFileSync(FILE, "utf-8"));
}

async function simpanPosts(posts) {
  if (PAKAI_REDIS) {
    await redis(["SET", KUNCI, JSON.stringify(posts)]);
    return;
  }
  fs.mkdirSync(path.dirname(FILE), { recursive: true });
  fs.writeFileSync(FILE, JSON.stringify(posts, null, 2));
}

async function resetPosts() {
  await simpanPosts(salinSeed());
}

const LOKASI = PAKAI_REDIS ? "Upstash Redis" : "file " + FILE;

module.exports = { bacaPosts, simpanPosts, resetPosts, PAKAI_REDIS, LOKASI };
