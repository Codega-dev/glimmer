// Generates the conformance fixtures: runs Mermaid's own parser on every
// corpus file and writes, per file, a JSON projection of what the parser's
// database holds. The Go tests (diagram/mermaid/conformance_test.go) project
// their reading of the same file to the same shape and compare.
//
//   npm ci && node gen.mjs
//
// Writes ../flowchart/<corpus dir>/<file>.json for each file Mermaid detects as
// a flowchart, and for each file in a flowchart corpus directory that Mermaid
// rejects (the fixture then holds the error). Output is deterministic.
import { JSDOM } from 'jsdom';
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const here = path.dirname(fileURLToPath(import.meta.url));
const corpus = path.join(here, '..', '..', 'corpus');
const outRoot = path.join(here, '..', 'flowchart');

const dom = new JSDOM('<!DOCTYPE html><body></body>', { pretendToBeVisual: true });
globalThis.window = dom.window;
globalThis.document = dom.window.document;
for (const k of ['navigator', 'DOMParser', 'Element', 'HTMLElement', 'SVGElement', 'Node']) {
  try { globalThis[k] = dom.window[k]; } catch { /* read-only in this runtime */ }
}
const { default: mermaid } = await import('mermaid');
mermaid.initialize({ startOnLoad: false });

// Corpus directories that hold flowcharts, and whether every file in them is
// meant to be one (so a rejection is recorded rather than skipped).
const dirs = [
  { dir: 'wiki', all: false },
  { dir: 'mermaid-12.4.1/flowchart', all: true },
];

function project(d) {
  const db = d.db;
  const subIDs = new Set(db.getSubGraphs().map((s) => s.id));
  return {
    ok: true,
    type: d.type,
    direction: db.getDirection() ?? null,
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    // A vertex whose id is a subgraph's is a subgraph that was styled or
    // clicked; it is listed under subgraphVertices, not as a node.
    vertices: [...db.getVertices().values()].filter((v) => !subIDs.has(v.id)).map(vertex(db)),
    subgraphVertices: [...db.getVertices().values()].filter((v) => subIDs.has(v.id)).map(vertex(db)),
    edges: db.getEdges().map((e) => ({
      start: e.start,
      end: e.end,
      text: e.text ?? '',
      type: e.type ?? null,
      stroke: e.stroke ?? null,
      length: e.length ?? null,
      id: e.isUserDefinedId ? e.id : null,
      style: e.style ?? null,
      classes: e.classes ?? [],
      interpolate: e.interpolate ?? null,
    })),
    subgraphs: db.getSubGraphs().map((s) => ({
      id: s.id,
      title: s.title ?? '',
      nodes: s.nodes,
      dir: s.dir ?? null,
      classes: s.classes ?? [],
    })),
    classes: [...db.getClasses().values()].map((c) => ({ id: c.id, styles: c.styles ?? [] })),
  };
}

const vertex = (db) => (v) => ({
  id: v.id,
  text: v.text ?? '',
  type: v.type ?? null,
  styles: v.styles ?? [],
  classes: v.classes ?? [],
  link: v.link ?? null,
  linkTarget: v.linkTarget ?? null,
  tooltip: db.getTooltip(v.id) ?? null,
});

let written = 0;
for (const { dir, all } of dirs) {
  const src = path.join(corpus, dir);
  const out = path.join(outRoot, dir);
  fs.rmSync(out, { recursive: true, force: true });
  for (const f of fs.readdirSync(src).filter((f) => f.endsWith('.mmd')).sort()) {
    const text = fs.readFileSync(path.join(src, f), 'utf8');
    let r;
    try {
      const d = await mermaid.mermaidAPI.getDiagramFromText(text);
      if (!d.type.startsWith('flowchart')) continue;
      r = project(d);
    } catch (e) {
      if (!all) continue;
      r = { ok: false, error: String(e.message).split('\n')[0] };
    }
    fs.mkdirSync(out, { recursive: true });
    fs.writeFileSync(path.join(out, f.replace(/\.mmd$/, '.json')), JSON.stringify(r, null, 1) + '\n');
    written++;
  }
}
console.log(`wrote ${written} fixtures`);
