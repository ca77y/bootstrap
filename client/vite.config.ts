import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react-swc";
import path from "path";
import { defineConfig } from "vite";

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"),
    },
  },
  build: {
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (id.includes("node_modules")) {
            // TipTap editor (large, used only on specific pages)
            if (id.includes("@tiptap") || id.includes("prosemirror") || id.includes("lowlight")) {
              return "vendor-editor";
            }
            // Radix UI components
            if (id.includes("@radix-ui")) {
              return "vendor-radix";
            }
            // PDF processing
            if (id.includes("pdfjs-dist")) {
              return "pdf";
            }
            // Auth & data fetching
            if (id.includes("@clerk") || id.includes("@tanstack")) {
              return "vendor-core";
            }
          }
        },
      },
    },
  },
  server: {
    port: 8080,
    host: true,
    watch: {
      usePolling: true,
    },
  },
  preview: {
    port: 8080,
  },
  // @ts-expect-error - test config is valid for vitest but not in vite types
  test: {
    globals: true,
    environment: "jsdom",
    setupFiles: "./src/test/setup.ts",
  },
});
