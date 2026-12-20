import { fileURLToPath, URL } from "node:url";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
export default defineConfig({
  base: "./",
  publicDir: "brand/public",
  plugins: [react()],
  resolve: { alias: { "@": fileURLToPath(new URL(".", import.meta.url)) } },
  server: { proxy: { "/inlet/v1": "http://127.0.0.1:31131" } },
  build: { outDir: "../.fino/frontend", emptyOutDir: true },
});
