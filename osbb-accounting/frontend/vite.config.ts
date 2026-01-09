/// <reference types="vitest" />
import { defineConfig } from "vitest/config";
import vue from "@vitejs/plugin-vue";
import wails from "@wailsio/runtime/plugins/vite";

export default defineConfig({
  plugins: [vue(), wails("./bindings")],
  test: {
    globals: true,
    environment: "jsdom",
  },
});
