import vue from '@vitejs/plugin-vue';
import { fileURLToPath, URL } from 'node:url';
import { defineConfig, type Plugin } from 'vite';
import svgLoader from 'vite-svg-loader';


// https://vite.dev/config/
export default defineConfig({
  base: '/',


  // Shortcuts
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  css: {
    preprocessorOptions: {
      // Maybe needs to be removed as it is not used lol
      scss: {
      },
    },
  },

  server: {
    host: '0.0.0.0',
    port: 5173,
    strictPort: true,
    hmr: {
      // Указываем браузеру стучаться за обновлениями в порт Nginx (8080)
      clientPort: 8080,
    },
  },
  devtools: {
    // Remove this `apply` property to enable devtools for build as well
    apply: 'serve',
  },
  plugins: [
    vue(),
    initSvgLoader(),
    dockerEditorRedirect(),
  ],
});

function initSvgLoader() {
  return svgLoader({
    svgoConfig: {
      plugins: [
        {
          name: 'preset-default',
          params: {
            overrides: {
              removeViewBox: false, // обязательно сохраняем viewBox для масштабирования
            },
          },
        },
        'removeDimensions', // автоматически убирает жёсткие width и height из svg-файлов
      ],
    },
  });
}

// Для редиректов из под /app/... сразу в корень проекта при запуске для dev 
function dockerEditorRedirect(): Plugin {
  return {
    name: 'docker-editor-redirect',
    apply: 'serve',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        if (!req.url?.startsWith('/__open-in-editor')) return next();

        const hostRoot = process.env.HOST_PROJECT_ROOT || '/mnt/d/projs/gsubot';
        const url = new URL(req.url, 'http://localhost');
        const fileParam = url.searchParams.get('file');

        if (fileParam) {
          const cleanHost = hostRoot.replace(/\\/g, '/').replace(/\/$/, '');
          const localPath = fileParam.startsWith('/app/')
            ? fileParam.replace(/^\/app/, cleanHost)
            : fileParam;

          const target = 'http://' + 'host.docker.internal' + ':39393/?f=' + encodeURIComponent(localPath);
          fetch(target).catch((err) => console.error('Bridge error:', err));

          res.statusCode = 200;
          res.end('ok');
          return;
        }

        next();
      });
    },
  };
}