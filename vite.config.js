import fs from 'node:fs';
import path from 'node:path';
import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';

function rapideHotFile() {
  const hotPath = path.resolve('public/hot');
  const cleanup = () => {
    if (fs.existsSync(hotPath)) fs.rmSync(hotPath, { force: true });
  };
  return {
    name: 'rapide-hot-file',
    configureServer(server) {
      server.httpServer?.once('listening', () => {
        const addr = server.httpServer.address();
        const port = typeof addr === 'object' && addr ? addr.port : 5173;
        fs.mkdirSync(path.dirname(hotPath), { recursive: true });
        fs.writeFileSync(hotPath, `http://localhost:${port}`);
      });
      server.httpServer?.once('close', cleanup);
      process.once('SIGINT', () => { cleanup(); process.exit(); });
      process.once('SIGTERM', () => { cleanup(); process.exit(); });
    },
    buildStart() {
      cleanup();
    },
  };
}

export default defineConfig(({ command }) => ({
  plugins: [svelte(), tailwindcss(), rapideHotFile()],
  publicDir: false,
  base: command === 'build' ? '/build/' : '/',
  server: {
    host: 'localhost',
    port: 5173,
    strictPort: true,
    cors: true,
    origin: 'http://localhost:5173',
    hmr: {
      host: 'localhost',
      port: 5173,
    },
  },
  build: {
    outDir: 'public/build',
    emptyOutDir: true,
    manifest: 'manifest.json',
    rollupOptions: {
      input: ['resources/js/app.js'],
    },
  },
}));
