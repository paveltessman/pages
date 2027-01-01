import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwind from "@tailwindcss/postcss";

export default defineConfig({
  plugins: [react()],
  css: { postcss: { plugins: [tailwind()] } },
  build: {
    // Preserve native light-dark() so runtime color-scheme changes take effect.
    cssTarget: "chrome123",
    rolldownOptions: {
      input: {
        manage: "src/manage.tsx",
        reader: "src/reader.ts",
        styles: "src/styles.css",
        editor: "src/editor.css",
        article: "src/reader.css",
      },
      output: {
        entryFileNames: "[name].js",
        assetFileNames: "[name][extname]",
      },
    },
  },
});
