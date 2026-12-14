import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The Go server (airtex serve) proxies nothing itself in dev: Vite forwards
// /api to it, so the frontend is same-origin in both dev and production.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/api": {
        target: "http://localhost:8790",
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: "dist",
    sourcemap: false,
  },
});
