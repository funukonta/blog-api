// npm run reset: kembalikan data ke isi awal (data/seed.json).
// Laptop: mengisi ulang data/posts.json.
// Database online: jalankan dengan variabel dari Vercel, lihat README.md.
const { resetPosts, LOKASI } = require("./penyimpanan");

resetPosts().then(function () {
  console.log("Data dikembalikan ke isi awal (" + LOKASI + ").");
});
