// Generates the conformance fixtures: runs Mermaid's own parser on every
// corpus file and writes, per file, a JSON projection of what the parser's
// database holds. The Go tests (diagram/mermaid/conformance_test.go) project
// their reading of the same file to the same shape and compare.
//
//   npm ci && node gen.mjs
//
// Writes ../<kind>/<corpus dir>/<file>.json for each file Mermaid detects as
// that kind (flowchart, state, sequence, er, class), and for each file in the kind's own corpus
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
// A sequence diagram's `box` statement asks the browser whether its first word is
// a colour (CSS.supports). jsdom has no CSS object, so Mermaid would fall to
// another test that compares a colour with its own re-serialisation and rejects
// `rgb(1,2,3)`; the stand-in asks jsdom's style parser, which is what a browser does.
{
  const probe = dom.window.document.createElement('div');
  dom.window.CSS = {
    supports: (prop, value) => {
      probe.style.color = '';
      probe.style.color = value;
      return prop === 'color' && probe.style.color !== '';
    },
  };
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
    kind: 'sequence',
    dirs: [{ dir: 'wiki', all: false }, { dir: 'mermaid-12.4.1/sequence', all: true }],
    accept: (type) => type === 'sequence',
    project: (d) => projectSequence(d),
  },
  {
    kind: 'er',
    dirs: [{ dir: 'mermaid-12.4.1/er', all: true }],
    accept: (type) => type === 'er',
    project: (d) => projectER(d),
  },
  {
    kind: 'class',
    dirs: [{ dir: 'wiki', all: false }, { dir: 'mermaid-12.4.1/class', all: true }],
    accept: (type) => type === 'classDiagram',
    project: (d) => projectClass(d),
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

// What a sequence diagram's database holds once parsed: the participants in
// the order they were made, the boxes, and every message of the list the
// renderer walks (notes, activations, fragment boundaries and autonumber
// statements are messages with a type), with the index each created and
// destroyed participant has in it. A participant's box is the box's place in
// the box list.
function projectSequence(d) {
  const db = d.db;
  const boxes = db.getBoxes();
  return {
    ok: true,
    type: d.type,
    title: db.getDiagramTitle() ?? '',
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    actors: [...db.getActors()].map(([id, a]) => ({
      id,
      name: a.name,
      description: a.description,
      wrap: a.wrap,
      type: a.type,
      box: a.box ? boxes.indexOf(a.box) : null,
      links: a.links ?? {},
      properties: a.properties ?? {},
    })),
    boxes: boxes.map((b) => ({ name: b.name ?? '', wrap: b.wrap, fill: b.fill, actorKeys: b.actorKeys })),
    messages: db.getMessages().map((m) => ({
      type: m.type ?? null,
      from: m.from ?? null,
      to: m.to ?? null,
      message: m.message ?? '',
      wrap: m.wrap,
      activate: m.activate ?? null,
      placement: m.placement ?? null,
      central: m.centralConnection ?? null,
    })),
    created: [...db.getCreatedActors()],
    destroyed: [...db.getDestroyedActors()],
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

// What a class diagram's database holds once parsed. A class's `styles` mixes
// its own `style` statements with the classDef lines that came after it, so the
// own statements are recorded separately: setCssStyle is wrapped once, here, on
// the database class every class diagram uses.
{
  const probe = await mermaid.mermaidAPI.getDiagramFromText('classDiagram\nclass A');
  const proto = Object.getPrototypeOf(probe.db);
  const orig = proto.setCssStyle;
  proto.setCssStyle = function (id, styles) {
    this.__own ??= new Map();
    if (styles && this.classes.has(id)) this.__own.set(id, [...(this.__own.get(id) ?? []), ...styles.flatMap((x) => x.split(','))]);
    return orig.call(this, id, styles);
  };
}

const member = (m) => {
  const det = m.getDisplayDetails();
  return {
    type: m.memberType,
    id: m.id,
    visibility: m.visibility,
    parameters: m.parameters ?? '',
    returnType: m.returnType ?? '',
    classifier: m.classifier,
    display: det.displayText,
    css: det.cssStyle,
  };
};

function projectClass(d) {
  const db = d.db;
  const own = db.__own ?? new Map();
  return {
    ok: true,
    type: d.type,
    direction: db.getDirection() ?? null,
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    classes: [...db.getClasses().values()].map((c) => ({
      id: c.id,
      generic: c.type ?? '',
      label: c.label,
      text: c.text,
      cssClasses: c.cssClasses.split(/\s+/).filter((x) => x),
      annotations: c.annotations,
      members: c.members.map(member),
      methods: c.methods.map(member),
      parent: c.parent ?? null,
      link: c.link ?? null,
      linkTarget: c.linkTarget ?? null,
      haveCallback: !!c.haveCallback,
      tooltip: c.tooltip ?? null,
      ownStyles: own.get(c.id) ?? [],
    })),
    relations: db.getRelations().map((r) => ({
      id1: r.id1,
      id2: r.id2,
      title1: r.relationTitle1,
      title2: r.relationTitle2,
      title: r.title ?? null,
      type1: r.relation.type1,
      type2: r.relation.type2,
      line: r.relation.lineType,
    })),
    notes: [...db.getNotes().values()].map((n) => ({ id: n.id, class: n.class ?? null, text: n.text, parent: n.parent ?? null })),
    interfaces: db.interfaces.map((i) => ({ id: i.id, label: i.label, classId: i.classId })),
    namespaces: [...db.getNamespaces().values()].map((n) => ({
      id: n.id,
      label: n.label,
      parent: n.parent ?? null,
      explicit: n.explicit,
      classes: [...n.classes.keys()],
      notes: [...n.notes.keys()],
    })),
    classDefs: [...db.styleClasses.entries()].map(([id, c]) => ({ id, styles: c.styles })),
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
