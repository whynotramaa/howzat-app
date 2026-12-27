import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, loadEnv } from "vite";
import { VitePWA } from "vite-plugin-pwa";
import { badgeArch, badgeName, badgeRings } from "./src/ui/logo";

export default defineConfig({
  plugins: [
    {
      name: "opening",
      transformIndexHtml: (page) =>
        page
          .replace("%ARCH%", badgeArch)
          .replace("%RINGS%", badgeRings)
          .replace("%NAME%", badgeName),
    },
    react(),
    tailwindcss(),
    VitePWA({
      strategies: "injectManifest",
      srcDir: "src",
      filename: "sw.ts",
      injectRegister: false,
      includeManifestIcons: false,
      injectManifest: {
        globPatterns: ["**/*.{js,css,html,woff2,svg,png,wasm}"],
        maximumFileSizeToCacheInBytes: 8 * 1024 * 1024,
      },
      manifest: {
        id: "/",
        name: "Howzat",
        short_name: "Howzat",
        description: "Scores, attendance and coaching for sports academies.",
        start_url: "/",
        scope: "/",
        display: "standalone",
        orientation: "portrait",
        background_color: "#FBFAF7",
        theme_color: "#FBFAF7",
        categories: ["sports"],
        icons: [
          { src: "/icons/192.png", sizes: "192x192", type: "image/png" },
          { src: "/icons/512.png", sizes: "512x512", type: "image/png" },
          { src: "/icons/maskable.png", sizes: "512x512", type: "image/png", purpose: "maskable" },
        ],
      },
    }),
  ],
  define: { __APP_VERSION__: JSON.stringify(loadEnv("", ".", "APP_").APP_VERSION ?? "dev") },
  build: { target: "es2022" },
  server: { proxy: { "/api": "http://127.0.0.1:8080", "/readyz": "http://127.0.0.1:8080" } },
});
