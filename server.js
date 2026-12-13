// blog-api versi online (dipasang trainer di Vercel + Upstash Redis).
// Endpoint & bentuk data sama persis dengan blog-api Pertemuan 8.
// Di laptop: npm install, lalu npm start (data di data/posts.json).

const express = require("express");
const { bacaPosts, simpanPosts, PAKAI_REDIS, LOKASI } = require("./penyimpanan");

const PORT = process.env.PORT || 3000;
const TAG_VALID = ["Inspirasi", "Ilustrasi", "Daily"];

const app = express();
app.use(express.json());

// Cek kesehatan untuk Docker/monitoring (tidak dicatat di log)
app.get("/health", function (req, res) {
  res.json({ ok: true });
});

// Izinkan halaman dari alamat lain (Live Server, Vercel trainee) memanggil API ini
app.use(function (req, res, next) {
  res.set("Access-Control-Allow-Origin", "*");
  res.set("Access-Control-Allow-Headers", "Content-Type");
  res.set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS");
  if (req.method === "OPTIONS") {
    return res.sendStatus(204);
  }
  console.log(req.method, req.url);
  next();
});

// Di Vercel file tidak bisa ditulis: wajib tersambung ke database
app.use(function (req, res, next) {
  if (process.env.VERCEL && !PAKAI_REDIS) {
    return res.status(500).json({
      pesan: "Database belum disambungkan. Vercel > Storage > Upstash Redis, lalu Redeploy."
    });
  }
  next();
});

// GET /api/posts  (opsional: ?tag=Ilustrasi)
app.get("/api/posts", async function (req, res) {
  let posts = await bacaPosts();
  if (req.query.tag) {
    posts = posts.filter(function (p) {
      return p.tag === req.query.tag;
    });
  }
  res.json(posts);
});

// GET /api/posts/:id
app.get("/api/posts/:id", async function (req, res) {
  const id = Number(req.params.id);
  const posts = await bacaPosts();
  const post = posts.find(function (p) {
    return p.id === id;
  });
  if (post) {
    res.json(post);
  } else {
    res.status(404).json({ pesan: "Postingan tidak ditemukan" });
  }
});

// POST /api/posts
app.post("/api/posts", async function (req, res) {
  const data = req.body || {};
  if (!data.title || !data.tag || !data.cover_url) {
    return res.status(400).json({ pesan: "title, tag, dan cover_url wajib diisi" });
  }
  if (!TAG_VALID.includes(data.tag)) {
    return res.status(400).json({ pesan: "tag harus salah satu dari: " + TAG_VALID.join(", ") });
  }
  const posts = await bacaPosts();
  const idTerbesar = posts.reduce(function (maks, p) {
    return Math.max(maks, p.id);
  }, 0);
  const postBaru = {
    id: idTerbesar + 1,
    title: String(data.title),
    tag: data.tag,
    cover_url: String(data.cover_url),
    content: String(data.content || ""),
    created_at: new Date().toISOString().slice(0, 10)
  };
  posts.unshift(postBaru);
  await simpanPosts(posts);
  res.status(201).json(postBaru);
});

// DELETE /api/posts/:id
app.delete("/api/posts/:id", async function (req, res) {
  const id = Number(req.params.id);
  const posts = await bacaPosts();
  const sisa = posts.filter(function (p) {
    return p.id !== id;
  });
  if (sisa.length === posts.length) {
    return res.status(404).json({ pesan: "Postingan tidak ditemukan" });
  }
  await simpanPosts(sisa);
  res.json({ pesan: "Postingan dihapus" });
});

// Alamat lain: 404
app.use(function (req, res) {
  res.status(404).json({ pesan: "Alamat API tidak ditemukan. Cek README.md" });
});

// Error tak terduga (misalnya database tidak bisa dihubungi)
app.use(function (error, req, res, next) {
  console.error(error);
  res.status(500).json({ pesan: "Server sedang bermasalah. Coba lagi sebentar." });
});

// Di laptop: nyalakan server. Di Vercel: Vercel yang memakai `app` di bawah.
if (require.main === module) {
  app.listen(PORT, function (error) {
    if (error) {
      console.log("GAGAL: port " + PORT + " sudah dipakai program lain.");
      process.exit(1);
    }
    console.log("blog-api jalan di http://localhost:" + PORT);
    console.log("Penyimpanan: " + LOKASI);
  });
}

module.exports = app;
