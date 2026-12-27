// vite.config.ts
import fs from "fs";
import path from "path";

import { heyApiPlugin } from "@hey-api/vite-plugin";
import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, loadEnv } from "vite";
import { configDefaults } from "vitest/config";

// https://vitejs.dev/config/
export default defineConfig(({ mode }) => {
  const isDev = process.env.NODE_ENV !== "production";
  const env = loadEnv(mode, process.cwd(), "");

  return {
    plugins: [
      // Please make sure that '@tanstack/router-plugin' is passed before '@vitejs/plugin-react'
      tanstackRouter({ target: "react", autoCodeSplitting: true }),
      react(),
      tailwindcss(),
      heyApiPlugin({
        vite: {
          apply: "serve",
        },
      }),
      // ...,
    ],
    server: {
      // Let Vite dev server listen on IPs other than localhost
      // Necessary for running Vite dev server in container since
      // localhost is container itself
      host: true,
      watch: {
        // Enable polling to make Vite work in Docker
        // Filesystem change events are not properly propagated
        // from Windows host folders into Linux containers if you
        // use bind mounts on Windows
        usePolling: true,
        interval: 500,
        ignored: ["**/node_modules/**", "**/.git/**", "**/dist/**"],
      },
      // https: isDev
      //   ? {
      //       key: fs.readFileSync("./certs/localhost+1-key.pem"),
      //       cert: fs.readFileSync("./certs/localhost+1.pem"),
      //     }
      //   : undefined,
      // proxy: {
      //   "/api": {
      //     target: env.VITE_BACKEND_URL,
      //     changeOrigin: true,
      //     secure: false,
      //     rewrite: (path) => path.replace(/^\/api/, ""),
      //   },
      // },
    },
    base: "/",
    resolve: {
      alias: {
        "#frontend": path.resolve(__dirname, "./src"),
        "@": path.resolve(__dirname, "/.src"),
      },
    },
    test: {
      globals: true,
      exclude: [...configDefaults.exclude, "tests*/**"],
    },
  };
});
