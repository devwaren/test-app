import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { TanStackRouterVite } from '@tanstack/router-vite-plugin';
import { checker } from 'vite-plugin-checker';

export default defineConfig({
  plugins: [
    TanStackRouterVite(),
    react(),
    checker({
      overlay: { initialIsOpen: true },
      typescript: true,
    }),

  ],
  resolve: {
    alias: { '@': '/src' },
  },
  server: {
    port: 5189,
    open: true,
  },
  build: {
    minify: 'terser', // Ensure 'terser' is used for minification
    terserOptions: {
      compress: {
        drop_console: true, // Remove console logs for production
        drop_debugger: true // Remove debugger statements for production
      },
      format: {
        comments: false, // Remove comments in the output
      },
    },
  },
});
