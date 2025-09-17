import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";

// https://vite.dev/config/
export default defineConfig({
  server: {
    host: true, // needed for Docker
    port: 4173, // match your EXPOSE/CMD
  },
  plugins: [svelte()],
});
