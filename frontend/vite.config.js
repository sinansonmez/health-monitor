import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
const backendTarget = process.env.VITE_API_BASE_URL ||
    `http://${process.env.APP_HOST || "localhost"}:${process.env.BACKEND_PORT || "7001"}`;
export default defineConfig({
    plugins: [react(), tailwindcss()],
    server: {
        proxy: {
            "/api": {
                target: backendTarget,
                changeOrigin: true,
            },
        },
    },
});
