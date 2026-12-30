import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig, loadEnv } from 'vite';

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '');
  const backendUrl = env.BACKEND_URL || 'https://localhost';

  return {
    plugins: [react(), tailwindcss()],
    build: {
      outDir: './dist',
      emptyOutDir: true,
      target: 'es2022',
      cssCodeSplit: true,
      rolldownOptions: {
        output: {
          entryFileNames: 'assets/[name].[hash].js',
          chunkFileNames: 'assets/[name].[hash].js',
          assetFileNames: 'assets/[name].[hash].[ext]',
          codeSplitting: {
            groups: [
              {
                name: 'react',
                test: /node_modules\/(react|react-dom|react-router|scheduler)\//,
                priority: 20,
              },
              {
                name: 'tanstack',
                test: /node_modules\/@tanstack\//,
                priority: 16,
              },
              {
                name: 'tiptap',
                test: /node_modules\/(@tiptap|prosemirror-[a-z-]+|@mantine\/tiptap|linkifyjs|orderedmap|rope-sequence|w3c-keyname)\//,
                priority: 15,
              },
              {
                name: 'mantine',
                test: /node_modules\/(@mantine\/(core|hooks|form|modals|notifications)|@floating-ui|clsx|react-textarea-autosize)\//,
                priority: 12,
              },
              {
                name: 'vendor',
                test: /node_modules\/(axios|zustand|zod|dompurify)\//,
                priority: 10,
              },
            ],
          },
        },
      },
    },
    server: {
      proxy: {
        // The backend services sit behind HAProxy, which serves a self-signed certificate locally.
        '/api': {
          target: backendUrl,
          changeOrigin: true,
          secure: false,
          xfwd: true,
        },
        // Public images (logos, question images), when CDN_PUBLIC_URL of the backend points to this server
        '/cdn': {
          target: backendUrl,
          changeOrigin: true,
          secure: false,
        },
      },
    },
    resolve: {
      tsconfigPaths: true,
    },
  };
});
