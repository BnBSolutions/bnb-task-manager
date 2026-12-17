import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The build goes straight into the Go server, which embeds and serves it.
export default defineConfig({
  plugins: [react()],
  build: {
    outDir: "../backend/internal/web/dist",
    emptyOutDir: true,
  },
  server: {
    proxy: { "/api": "http://localhost:8080" },
  },
});
