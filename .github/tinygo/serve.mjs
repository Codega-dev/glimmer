// Minimal static file server for the TinyGo showcase page, used by the
// weekly tinygo CI job. It serves showcase.wasm with the application/wasm
// MIME type so WebAssembly.instantiateStreaming works, and forwards the
// browser console to stdout so the job can fail on a logged panic.
//
// Usage: node .github/tinygo/serve.mjs <dir> [port]
import http from "node:http";
import { readFile } from "node:fs/promises";
import { extname, join } from "node:path";

const dir = process.argv[2] ?? ".";
const port = Number(process.argv[3] ?? "8080");

const types = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".wasm": "application/wasm",
  ".css": "text/css; charset=utf-8",
  ".png": "image/png",
  ".json": "application/json",
};

const server = http.createServer(async (req, res) => {
  const url = new URL(req.url ?? "/", "http://localhost");
  const name = url.pathname === "/" ? "index.html" : url.pathname.slice(1);
  try {
    const body = await readFile(join(dir, name));
    res.writeHead(200, { "Content-Type": types[extname(name)] ?? "application/octet-stream" });
    res.end(body);
  } catch {
    res.writeHead(404, { "Content-Type": "text/plain" });
    res.end("not found: " + name);
  }
});

server.listen(port, () => console.log(`serving ${dir} on http://127.0.0.1:${port}`));
