import fs from 'node:fs/promises';
import express from 'express';
import { Transform } from 'node:stream';
import compression from 'compression';
import sirv from 'sirv';
import { createServer, ViteDevServer } from 'vite';
import { NodeReadableStream } from './server';

const isProduction = process.env.NODE_ENV === 'production';
const port = process.env.PORT || 5189;
const base = process.env.BASE || '/';
const ABORT_DELAY = 10000;

(async () => {
  const templateHtml = isProduction
    ? await fs.readFile('./dist/client/index.html', 'utf-8')
    : '';
  const ssrManifest = isProduction
    ? JSON.parse(await fs.readFile('./dist/client/.vite/ssr-manifest.json', 'utf-8'))
    : undefined;

  const app = express();
  let vite: ViteDevServer | undefined;

  if (!isProduction) {
    vite = await createServer({
      server: { middlewareMode: true },
      appType: 'custom',
      base,
    });
    app.use(vite.middlewares);
  } else {
    app.use(compression());
    app.use(base, sirv('./dist/client', { extensions: [] }));
  }

  app.use('*', async (req, res) => {
    try {
      const url = req.originalUrl.replace(base, '');
      let template: NodeJS.ReadableStream | string;
      let render: NodeReadableStream;

      // Load appropriate template and render function
      if (!isProduction) {
        template = await fs.readFile('./index.html', 'utf-8');
        template = await vite!.transformIndexHtml(url, template);
        render = (await vite!.ssrLoadModule('/src/ssr.tsx')).render;
      } else {
        template = templateHtml;
        // @ts-ignore
        const { render: renderFn } = await import('../dist/server/ssr.js');
        render = renderFn;
      }

      let didError = false;

      const { pipe, abort } = render(url, ssrManifest, {
        onShellError() {
          res.status(500).send('<h1>Something went wrong</h1>');
        },
        onShellReady() {
          res.status(didError ? 500 : 200).set({ 'Content-Type': 'text/html' });

          const transformStream = new Transform({
            transform(chunk, encoding, callback) {
              res.write(chunk, encoding);
              callback();
            },
          });

          const [htmlStart, htmlEnd] = template.split(`<!--app-html-->`);
          res.write(htmlStart);
          transformStream.on('finish', () => {
            res.end(htmlEnd);
          });
          pipe(transformStream);
        },
        onError(error: Error) {
          didError = true;
          console.error(error);
        },
      });

      setTimeout(() => {
        abort();
      }, ABORT_DELAY);
    } catch (e) {
      vite?.ssrFixStacktrace((e as Error));
      console.error(e);
      res.status(500).end('<h1>Internal Server Error</h1>');
    }
  });

  app.listen(port, () => {
    console.log(`SSR React Hydrate Server started at http://localhost:${port}`);
  });
})();
