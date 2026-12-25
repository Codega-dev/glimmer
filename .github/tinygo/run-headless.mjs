// Headless Chrome driver for the weekly tinygo CI job.
//
// It opens the served TinyGo showcase page in headless Chrome with software
// WebGL (SwiftShader), waits for the first frames, takes a screenshot, and
// prints the console log. The job fails when the console shows a panic or
// the screenshot is judged blank or flat by cmd/wasm-frame-check.
//
// This script only uses the DevTools protocol over HTTP/WebSocket built into
// Node 22+ (global WebSocket), so the job needs no extra npm packages.
//
// Usage: node .github/tinygo/run-headless.mjs <url> <screenshot.png> [seconds]
import { writeFile } from "node:fs/promises";
import { spawn } from "node:child_process";

const url = process.argv[2];
const shotPath = process.argv[3];
const waitSeconds = Number(process.argv[4] ?? "15");
if (!url || !shotPath) {
  console.error("usage: run-headless.mjs <url> <screenshot.png> [seconds]");
  process.exit(2);
}

const chrome = process.env.CHROME_BIN ?? "google-chrome";
const port = 9222;
const args = [
  "--headless=new",
  `--remote-debugging-port=${port}`,
  "--no-sandbox",
  "--disable-gpu-sandbox",
  "--use-gl=angle",
  "--use-angle=swiftshader-webgl",
  "--enable-unsafe-swiftshader",
  "--window-size=1280,800",
  "about:blank",
];
const proc = spawn(chrome, args, { stdio: ["ignore", "pipe", "pipe"] });
proc.stdout.on("data", (d) => process.stdout.write(`[chrome] ${d}`));
proc.stderr.on("data", (d) => process.stderr.write(`[chrome] ${d}`));

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
async function getJson(path) {
  const res = await fetch(`http://127.0.0.1:${port}${path}`);
  if (!res.ok) throw new Error(`CDP ${path}: ${res.status}`);
  return res.json();
}

try {
  let targets;
  for (let i = 0; i < 50; i++) {
    try { targets = await getJson("/json"); break; } catch { await sleep(200); }
  }
  if (!targets) throw new Error("Chrome DevTools endpoint never came up");
  const page = targets.find((t) => t.type === "page");
  if (!page) throw new Error("no page target in Chrome");
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej; });

  let nextId = 1;
  const pending = new Map();
  const consoleLines = [];
  ws.onmessage = (ev) => {
    const msg = JSON.parse(ev.data);
    if (msg.id && pending.has(msg.id)) {
      const { resolve, reject } = pending.get(msg.id);
      pending.delete(msg.id);
      msg.error ? reject(new Error(JSON.stringify(msg.error))) : resolve(msg.result);
    }
    if (msg.method === "Runtime.consoleAPICalled") {
      const text = msg.params.args.map((a) => a.value ?? a.description ?? "").join(" ");
      consoleLines.push(`${msg.params.type}: ${text}`);
    }
    if (msg.method === "Runtime.exceptionThrown") {
      consoleLines.push(`exception: ${msg.params.exceptionDetails.text} ${msg.params.exceptionDetails.exception?.description ?? ""}`);
    }
    if (msg.method === "Log.entryAdded") {
      consoleLines.push(`${msg.params.entry.level}: ${msg.params.entry.text}`);
    }
  };
  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      const id = nextId++;
      pending.set(id, { resolve, reject });
      ws.send(JSON.stringify({ id, method, params }));
    });

  await send("Runtime.enable");
  await send("Log.enable");
  await send("Page.enable");
  await send("Page.navigate", { url });
  await sleep(waitSeconds * 1000);
  const shot = await send("Page.captureScreenshot", { format: "png" });
  await writeFile(shotPath, Buffer.from(shot.data, "base64"));
  console.log(`screenshot written to ${shotPath}`);
  console.log("--- console ---");
  for (const line of consoleLines) console.log(line);
  console.log("--- end console ---");
  if (consoleLines.some((l) => /panic/i.test(l))) {
    console.error("console shows a panic");
    process.exitCode = 1;
  }
  ws.close();
} finally {
  proc.kill("SIGTERM");
}
