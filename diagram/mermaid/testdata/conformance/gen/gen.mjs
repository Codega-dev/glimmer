// Generates the conformance fixtures: runs Mermaid's own parser on every
// corpus file and writes, per file, a JSON projection of what the parser's
// database holds. The Go tests (diagram/mermaid/conformance_test.go) project
// their reading of the same file to the same shape and compare.
//
//   npm ci && node gen.mjs
//
// Writes ../<kind>/<corpus dir>/<file>.json for each file Mermaid detects as
// that kind (flowchart, state, er), and for each file in the kind's own corpus
// directory that Mermaid rejects (the fixture then holds the error). Output is
// deterministic.
import { JSDOM } from 'jsdom';
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const here = path.dirname(fileURLToPath(import.meta.url));
const corpus = path.join(here, '..', '..', 'corpus');
const confRoot = path.join(here, '..');

const dom = new JSDOM('<!DOCTYPE html><body></body>', { pretendToBeVisual: true });
globalThis.window = dom.window;
globalThis.document = dom.window.document;
for (const k of ['navigator', 'DOMParser', 'Element', 'HTMLElement', 'SVGElement', 'Node']) {
  try { globalThis[k] = dom.window[k]; } catch { /* read-only in this runtime */ }
}
const { default: mermaid } = await import('mermaid');
mermaid.initialize({ startOnLoad: false });

// Per kind: the corpus directories that hold it, whether every file in a
// directory is meant to be one (so a rejection is recorded rather than
// skipped), the Mermaid diagram type it is, and its projection.
const kinds = [
  {
    kind: 'flowchart',
    dirs: [{ dir: 'wiki', all: false }, { dir: 'mermaid-12.4.1/flowchart', all: true }],
    accept: (type) => type.startsWith('flowchart'),
    project: (d) => project(d),
  },
  {
    kind: 'state',
    dirs: [{ dir: 'wiki', all: false }, { dir: 'mermaid-12.4.1/state', all: true }],
    accept: (type) => type === 'stateDiagram',
    project: (d) => projectState(d),
  },
  {
    kind: 'er',
    dirs: [{ dir: 'mermaid-12.4.1/er', all: true }],
    accept: (type) => type === 'er',
    project: (d) => projectER(d),
  },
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

// What a state diagram's database holds once parsed: the nodes and edges the
// renderer is given (db.getData()), with what a render would invent left out.
// Mermaid names the last region of a composite with a random id; it is renamed
// after its composite so the output is the same on every run. The CSS classes
// Mermaid adds itself (statediagram-*) are dropped.
const randomID = /\bid-[a-z0-9]+-\d+/g;
function projectState(d) {
  const db = d.db;
  const data = db.getData();
  const rename = new Map();
  for (const n of data.nodes) {
    if (n.shape === 'divider' && n.isGroup && /^id-[a-z0-9]+-\d+$/.test(n.id)) {
      rename.set(n.id, `divider-tail:${n.parentId ?? 'root'}`);
    }
  }
  const fix = (s) => (s == null ? s : s.replace(randomID, (m) => rename.get(m) ?? m));
  const nodes = data.nodes
    // A note's anchor group is drawing machinery; the note and its edge say it.
    .filter((n) => n.shape !== 'noteGroup')
    .map((n) => ({
      id: fix(n.id),
      label: typeof n.label === 'string' ? fix(n.label) : '',
      description: Array.isArray(n.description) ? n.description : [],
      shape: n.shape ?? null,
      isGroup: !!n.isGroup,
      parentId: fix(n.parentId ?? null),
      dir: n.isGroup ? (n.dir ?? null) : null,
      classes: (n.cssClasses ?? '').split(/\s+/).filter((c) => c && !c.startsWith('statediagram-')),
      styles: n.cssStyles ?? [],
      position: n.position ?? null,
    }));
  return {
    ok: true,
    type: d.type,
    direction: data.direction ?? null,
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    nodes,
    edges: data.edges.map((e) => ({
      start: fix(e.start),
      end: fix(e.end),
      label: e.label ?? '',
      note: (e.classes ?? '').includes('note-edge'),
    })),
    classes: [...db.getClasses().values()].map((c) => ({ id: c.id, styles: c.styles ?? [] })),
  };
}

// What an entity relationship diagram's database holds once parsed. Entities
// are listed as the database keeps them (name, alias, attributes, class names,
// styles); a relationship's ends are named, not given Mermaid's generated ids;
// the subgraphs are as the database lists them (inner first, members as the
// statements gave them); and `nodes` is what getData() hands the renderer, which
// is where a node's parent is decided. The class `default` every entity starts
// with is left out.
function projectER(d) {
  const db = d.db;
  const names = new Map();
  for (const [name, e] of db.getEntities()) names.set(e.id, name);
  const nm = (id) => names.get(id) ?? id;
  const data = db.getData();
  return {
    ok: true,
    type: d.type,
    direction: db.getDirection() ?? null,
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    entities: [...db.getEntities()].map(([name, e]) => ({
      name,
      alias: e.alias ?? '',
      attributes: e.attributes.map((a) => ({ type: a.type, name: a.name, keys: a.keys ?? [], comment: a.comment ?? '' })),
      classes: (e.cssClasses ?? '').split(' ').filter((c) => c && c !== 'default'),
      styles: e.cssStyles ?? [],
    })),
    relationships: db.getRelationships().map((r) => ({
      a: nm(r.entityA),
      role: r.roleA,
      b: nm(r.entityB),
      cardA: r.relSpec.cardA,
      cardB: r.relSpec.cardB,
      relType: r.relSpec.relType,
    })),
    subgraphs: db.getSubGraphs().map((s) => ({
      id: s.id,
      title: s.title,
      nodes: s.nodes,
      dir: s.dir ?? null,
      classes: s.classes,
      styles: s.cssStyles ?? [],
    })),
    nodes: data.nodes.map((n) => ({
      name: n.isGroup ? n.id : n.placementId,
      isGroup: !!n.isGroup,
      parentId: n.parentId ?? null,
    })),
    classes: [...db.getClasses().values()].map((c) => ({ id: c.id, styles: c.styles ?? [] })),
  };
}

let written = 0;
for (const { kind, dirs, accept, project: proj } of kinds) {
  for (const { dir, all } of dirs) {
    const src = path.join(corpus, dir);
    const out = path.join(confRoot, kind, dir);
    fs.rmSync(out, { recursive: true, force: true });
    for (const f of fs.readdirSync(src).filter((f) => f.endsWith('.mmd')).sort()) {
      const text = fs.readFileSync(path.join(src, f), 'utf8');
      let r;
      try {
        const d = await mermaid.mermaidAPI.getDiagramFromText(text);
        if (!accept(d.type)) continue;
        r = proj(d);
      } catch (e) {
        if (!all) continue;
        r = { ok: false, error: String(e.message).split('\n')[0] };
      }
      fs.mkdirSync(out, { recursive: true });
      fs.writeFileSync(path.join(out, f.replace(/\.mmd$/, '.json')), JSON.stringify(r, null, 1) + '\n');
      written++;
    }
  }
}
console.log(`wrote ${written} fixtures`);
