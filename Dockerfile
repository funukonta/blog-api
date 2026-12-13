# blog-api-online dalam container.
# Data postingan disimpan di /data/posts.json (pasang volume di /data agar tidak hilang).
FROM node:22-alpine

WORKDIR /app
ENV NODE_ENV=production \
    PORT=3000 \
    DATA_FILE=/data/posts.json

# Paket dulu (lapisan ini di-cache selama package*.json tidak berubah)
COPY package.json package-lock.json ./
RUN npm ci --omit=dev && npm cache clean --force

COPY server.js penyimpanan.js reset.js ./
COPY data/seed.json ./data/seed.json

# Jalankan sebagai user biasa, bukan root
RUN mkdir -p /data && chown node:node /data
USER node
VOLUME /data

EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:3000/health > /dev/null || exit 1

CMD ["node", "server.js"]
