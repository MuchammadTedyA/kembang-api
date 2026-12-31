// Runs the API on this computer. Vercel doesn't use this file.
import { createServer } from 'node:http';
import { Readable } from 'node:stream';
import { pipeline } from 'node:stream/promises';
import { pathToFileURL } from 'node:url';
import * as kembang from './api/kembang.js';

export const server = createServer(async (req, res) => {
  const url = new URL(req.url, 'http://localhost');
  if (url.pathname !== '/api/kembang') return res.writeHead(404).end('not found\n');
  if (req.method !== 'GET' && req.method !== 'HEAD') return res.writeHead(405).end();

  const gone = new AbortController();
  res.on('close', () => gone.abort());
  const response = kembang[req.method](new Request(url, { method: req.method, signal: gone.signal }));
  res.writeHead(response.status, Object.fromEntries(response.headers));
  if (!response.body) return res.end();
  // Rejects when the viewer disconnects, which is normal.
  await pipeline(Readable.fromWeb(response.body), res).catch(() => {});
});

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) {
  const port = Number(process.env.PORT) || 3000;
  server.listen(port, '127.0.0.1', () => {
    console.log(`listening on http://localhost:${port}/api/kembang`);
  });
}
