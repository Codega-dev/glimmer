// Generates the conformance fixtures: runs Mermaid's own parser on every
// corpus file and writes, per file, a JSON projection of what the parser's
// database holds. The Go tests (diagram/mermaid/conformance_test.go) project
// their reading of the same file to the same shape and compare.
//
//   npm ci && node gen.mjs
//
// Writes ../<kind>/<corpus dir>/<file>.json for each file Mermaid detects as
// that kind (flowchart, state, sequence, er, class, pie, xychart, sankey, gantt, mindmap, c4, block, architecture), and for each file in the kind's own corpus
// directory that Mermaid rejects (the fixture then holds the error). Output is
// deterministic. Kind names given as arguments (`node gen.mjs mindmap`) limit the
// run to those kinds; none means all.
//
// A gantt schedule reads the clock and the time zone: a date format with no year
// takes today's, an unknown id means today, and dayjs works in local time. Both
// are fixed here so the fixtures are the same on every machine and every day.
process.env.TZ = 'UTC';
{
  const FIXED = Date.UTC(2030, 5, 15, 9, 30, 0); // 2030-06-15T09:30:00Z
  const RealDate = Date;
  globalThis.Date = class extends RealDate {
    constructor(...a) { if (a.length === 0) super(FIXED); else super(...a); }
    static now() { return FIXED; }
  };
}
import { JSDOM } from 'jsdom';
import fs from 'fs';
import { execFileSync } from 'child_process';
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
  {
    kind: 'pie',
    dirs: [{ dir: 'mermaid-12.4.1/pie', all: true }],
    accept: (type) => type === 'pie',
    project: (d) => projectPie(d),
    config: (c) => ({ textPosition: c.pie?.textPosition ?? null, donutHole: c.pie?.donutHole ?? null, legendPosition: c.pie?.legendPosition ?? null, highlightSlice: c.pie?.highlightSlice ?? null }),
  },
  {
    kind: 'xychart',
    dirs: [{ dir: 'mermaid-12.4.1/xychart', all: true }],
    accept: (type) => type === 'xychart',
    project: (d) => projectXY(d),
    config: (c) => ({ showDataLabel: c.xyChart?.showDataLabel ?? null, showDataLabelOutsideBar: c.xyChart?.showDataLabelOutsideBar ?? null, showLegend: c.xyChart?.showLegend ?? null, showTitle: c.xyChart?.showTitle ?? null }),
  },
  {
    kind: 'sankey',
    dirs: [{ dir: 'mermaid-12.4.1/sankey', all: true }],
    accept: (type) => type === 'sankey',
    project: (d) => projectSankey(d),
    config: (c) => ({ showValues: c.sankey?.showValues ?? null, linkColor: c.sankey?.linkColor ?? null, nodeAlignment: c.sankey?.nodeAlignment ?? null, prefix: c.sankey?.prefix ?? null, suffix: c.sankey?.suffix ?? null, labelStyle: c.sankey?.labelStyle ?? null, nodeColors: c.sankey?.nodeColors ?? null }),
  },
  {
    kind: 'gantt',
    // ganttDb keeps a table of task ids that clear() never empties, so an id an
    // earlier diagram defined would answer to `after` in a later one. Each file
    // is read in a process of its own.
    isolate: true,
    dirs: [{ dir: 'mermaid-12.4.1/gantt', all: true }, { dir: 'gantt-schedule', all: true }],
    accept: (type) => type === 'gantt',
    project: (d) => projectGantt(d),
    config: (c) => ({ displayMode: c.gantt?.displayMode ?? null, topAxis: c.gantt?.topAxis ?? null, numberSectionStyles: c.gantt?.numberSectionStyles ?? null, axisFormat: c.gantt?.axisFormat ?? null, tickInterval: c.gantt?.tickInterval ?? null }),
  },
  {
    kind: 'mindmap',
    dirs: [{ dir: 'mermaid-12.4.1/mindmap', all: true }, { dir: 'mindmap-odd', all: true }],
    accept: (type) => type === 'mindmap',
    project: (d) => projectMindmap(d),
    config: (c) => ({ colorBy: c.mindmap?.colorBy ?? null, padding: c.mindmap?.padding ?? null, maxNodeWidth: c.mindmap?.maxNodeWidth ?? null }),
  },
  {
    kind: 'c4',
    // commonDb keeps the accessibility description between diagrams (c4Db's
    // clear() does not reset it), so each file is read by a fresh process.
    isolate: true,
    dirs: [{ dir: 'mermaid-12.4.1/c4', all: true }, { dir: 'c4-quirks', all: true }],
    accept: (type) => type === 'c4',
    project: (d) => projectC4(d),
  },
  {
    kind: 'block',
    dirs: [{ dir: 'mermaid-12.4.1/block', all: true }, { dir: 'block-odd', all: true }],
    accept: (type) => type === 'block',
    project: (d) => projectBlock(d),
    config: (c) => ({ padding: c.block?.padding ?? null }),
  },
  {
    kind: 'architecture',
    dirs: [{ dir: 'mermaid-12.4.1/architecture', all: true }, { dir: 'architecture-odd', all: true }],
    accept: (type) => type === 'architecture',
    project: (d) => projectArchitecture(d),
    config: (c) => {
      const a = c.architecture ?? {};
      const o = {};
      for (const k of ['iconSize', 'padding', 'fontSize', 'randomize', 'nodeSeparation', 'idealEdgeLengthMultiplier', 'edgeElasticity', 'numIter', 'seed']) o[k] = a[k] ?? null;
      return o;
    },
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

// What a pie chart's database holds: the slices in order with their values, the
// flag and the texts. A negative value makes the database throw, so the file is
// recorded as rejected.
function projectPie(d) {
  const db = d.db;
  return {
    ok: true,
    type: d.type,
    title: db.getDiagramTitle() ?? '',
    showData: db.getShowData(),
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    sections: [...db.getSections()].map(([label, value]) => ({ label, value })),
  };
}

// What an XY chart's database holds: the data it is going to draw, with the
// ranges and categories it derived. An infinite bound (no data) is null.
function projectXY(d) {
  const db = d.db;
  const data = db.getXYChartData();
  const axis = (a) => (a.type === 'band'
    ? { type: 'band', title: a.title, categories: a.categories }
    : { type: 'linear', title: a.title, min: Number.isFinite(a.min) ? a.min : null, max: Number.isFinite(a.max) ? a.max : null });
  return {
    ok: true,
    type: d.type,
    title: db.getDiagramTitle() ?? '',
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    orientation: db.getChartConfig().chartOrientation,
    xAxis: axis(data.xAxis),
    yAxis: axis(data.yAxis),
    plots: data.plots.map((p) => ({
      type: p.type,
      title: p.title,
      data: p.data.map(([x, y]) => [x, y ?? null]),
      pointLabels: p.pointLabels ?? null,
    })),
  };
}

// What a sankey diagram's database holds: the nodes in the order they were
// met and the links in row order. A value that is not a number (parseFloat of
// text with no number in it) is null.
function projectSankey(d) {
  const db = d.db;
  const g = db.getGraph();
  return {
    ok: true,
    type: d.type,
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    nodes: g.nodes.map((n) => n.id),
    links: g.links.map((l) => ({ source: l.source, target: l.target, value: Number.isFinite(l.value) ? l.value : null })),
  };
}

// What a gantt chart's database holds: its settings, its sections, and its tasks
// as getTasks() schedules them (the clock and the zone are fixed above). A
// chart that cannot be scheduled (a date that is not a date, nothing left that
// `excludes` does not exclude, a task with no start and nothing before it)
// makes getTasks throw; the message is recorded and there are no tasks.
function projectGantt(d) {
  const db = d.db;
  const iso = (t) => (t instanceof Date && !isNaN(t) ? t.toISOString() : null);
  const out = {
    ok: true,
    type: d.type,
    title: db.getDiagramTitle() ?? '',
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    dateFormat: db.getDateFormat(),
    axisFormat: db.getAxisFormat(),
    tickInterval: db.getTickInterval() ?? null,
    todayMarker: db.getTodayMarker(),
    excludes: db.getExcludes(),
    includes: db.getIncludes(),
    weekday: db.getWeekday(),
    inclusiveEndDates: db.endDatesAreInclusive(),
    topAxis: db.topAxisEnabled(),
    displayMode: db.getDisplayMode(),
    sections: db.getSections(),
    links: [...db.getLinks()].map(([id, href]) => ({ id, href })),
  };
  try {
    out.tasks = db.getTasks().map((t) => ({
      id: t.id,
      name: t.task,
      section: t.section,
      active: !!t.active, done: !!t.done, crit: !!t.crit, milestone: !!t.milestone, vert: !!t.vert,
      classes: t.classes,
      start: iso(t.startTime),
      end: iso(t.endTime),
      renderEnd: iso(t.renderEndTime),
      manualEnd: !!t.manualEndTime,
    }));
  } catch (e) {
    out.scheduleError = String(e.message).split('\n')[0];
    out.tasks = [];
  }
  return out;
}

// What a mindmap's database holds: the tree, each node with the id and the
// text it was written with, its shape type, its icon and classes, and the
// level it was given (the indentation less the root's).
function projectMindmap(d) {
  const node = (n) => ({
    id: n.nodeId,
    descr: n.descr,
    type: n.type,
    icon: n.icon ?? null,
    class: n.class ?? null,
    level: n.level,
    children: n.children.map(node),
  });
  const root = d.db.getMindmap();
  return { ok: true, type: d.type, root: root ? node(root) : null };
}

// What a C4 diagram's database holds once parsed: the shapes, boundaries (the
// built-in `global` one left out) and relations in declaration order, with the
// text objects Mermaid wraps (`{ text }`) flattened. A value a named argument
// set on a key this projection does not list is not part of it.
const c4Flat = (v) => (v == null ? null : typeof v === 'object' ? (v.text ?? null) : v);
const c4Pick = (o, keys) => Object.fromEntries(keys.map((k) => [k, c4Flat(o[k])]));
const c4Style = ['bgColor', 'fontColor', 'borderColor', 'shadowing', 'shape', 'legendText', 'legendSprite'];
function projectC4(d) {
  const db = d.db;
  return {
    ok: true,
    type: d.type,
    c4Type: db.getC4Type() ?? null,
    title: db.getTitle() ?? '',
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    shapeInRow: db.getC4ShapeInRow(),
    boundaryInRow: db.getC4BoundaryInRow(),
    shapes: db.getC4ShapeArray().map((s) => c4Pick(s, ['alias', 'label', 'typeC4Shape', 'descr', 'techn', 'type', 'sprite', 'tags', 'link', 'parentBoundary', ...c4Style])),
    boundaries: db.getBoundaries().filter((b) => b.alias !== 'global').map((b) => c4Pick(b, ['alias', 'label', 'type', 'descr', 'techn', 'tags', 'link', 'sprite', 'nodeType', 'parentBoundary', ...c4Style])),
    rels: db.getRels().map((r) => {
      const o = c4Pick(r, ['type', 'from', 'to', 'label', 'techn', 'descr', 'sprite', 'tags', 'link', 'textColor', 'lineColor']);
      o.offsetX = Number.isNaN(r.offsetX) ? 'NaN' : (r.offsetX ?? null);
      o.offsetY = Number.isNaN(r.offsetY) ? 'NaN' : (r.offsetY ?? null);
      return o;
    }),
  };
}

// What a block diagram's database holds: the hierarchy of blocks as getBlocks()
// gives it (a nested block's children inside it), the edges in order and the
// classes. Mermaid names an anonymous nested block and a `space` with a random id,
// and splits `space:N` into N blocks that share one label; both are written in a
// form that is the same on every run (`<block>`, and one `{space: N}` entry for
// the blocks of one statement). A block the database holds that no block's
// children lead to is `hidden` (a `class` statement that named an id before its
// declaration makes one: the declaration after it is never drawn).
const randomBlockID = /^id-[a-z0-9]+-\d+(-\d+)?$/;
function projectBlock(d) {
  const db = d.db;
  const generated = (b) => randomBlockID.test(b.id);
  const reach = new Set();
  const list = (blocks) => {
    const out = [];
    for (let i = 0; i < blocks.length; i++) {
      const b = blocks[i];
      reach.add(b.id);
      if (b.type === 'space') {
        let n = 1;
        while (i + 1 < blocks.length && blocks[i + 1].type === 'space' && blocks[i + 1].label === b.label) { n++; i++; reach.add(blocks[i].id); }
        out.push({ space: n });
        continue;
      }
      out.push({
        id: generated(b) ? '<block>' : b.id,
        type: b.type ?? null,
        label: b.label ?? null,
        span: b.widthInColumns ?? null,
        columns: b.columns ?? null,
        directions: b.directions ?? null,
        classes: b.classes ?? [],
        styles: b.styles ?? [],
        children: list(b.children ?? []),
      });
    }
    return out;
  };
  const root = db.getBlock('root');
  const blocks = list(db.getBlocks());
  const flat = db.getBlocksFlat();
  return {
    ok: true,
    type: d.type,
    columns: root.columns ?? null,
    blocks,
    hidden: flat.filter((b) => b.id !== 'root' && !reach.has(b.id) && !generated(b)).map((b) => b.id),
    edges: db.getEdges().map((e) => ({
      start: e.start ?? null,
      end: e.end ?? null,
      label: e.label ?? '',
      arrowTypeStart: e.arrowTypeStart ?? '',
      arrowTypeEnd: e.arrowTypeEnd ?? '',
      thickness: e.thickness ?? null,
      pattern: e.pattern ?? null,
    })),
    classes: [...db.getClasses().values()].map((c) => ({ id: c.id, styles: c.styles ?? [], textStyles: c.textStyles ?? [] })),
  };
}

// What an architecture diagram's database holds: the groups, services, junctions,
// edges and alignment hints as it keeps them, and the three structures it works
// out for the renderer (getDataStructures): each node's adjacency by pair of
// sides, the spatial maps with their cells in insertion order, and how groups that
// edges join are aligned. A node's edge list is left out; the edges say it.
function projectArchitecture(d) {
  const db = d.db;
  const ds = db.getDataStructures();
  const n = (v) => v ?? null;
  return {
    ok: true,
    type: d.type,
    title: db.getDiagramTitle() ?? '',
    accTitle: db.getAccTitle() ?? '',
    accDescr: db.getAccDescription() ?? '',
    groups: db.getGroups().map((g) => ({ id: g.id, icon: n(g.icon), title: n(g.title), in: n(g.in) })),
    services: db.getServices().map((s) => ({ id: s.id, icon: n(s.icon), iconText: n(s.iconText), title: n(s.title), in: n(s.in) })),
    junctions: db.getJunctions().map((j) => ({ id: j.id, in: n(j.in) })),
    edges: db.getEdges().map((e) => ({
      lhsId: e.lhsId, lhsDir: e.lhsDir, lhsInto: !!e.lhsInto, lhsGroup: !!e.lhsGroup,
      rhsId: e.rhsId, rhsDir: e.rhsDir, rhsInto: !!e.rhsInto, rhsGroup: !!e.rhsGroup,
      title: n(e.title),
    })),
    hints: db.getLayoutHints().map((h) => ({ direction: h.direction, members: h.members })),
    adj: [...ds.adjList].map(([id, m]) => [id, [...m].map(([pair, to]) => [pair, to])]),
    maps: ds.spatialMaps.map((m) => [...m].map(([id, [x, y]]) => [id, x, y])),
    groupAlignments: [...ds.groupAlignments].map(([k, v]) => [k, v]),
  };
}

// The configuration Mermaid applies to a text: its front matter's `config` and
// its init directives, merged as render() does before it draws. (render() then
// fails under jsdom, which has no stylesheets; the configuration is set by then.)
async function configOf(text) {
  mermaid.mermaidAPI.reset();
  try { await mermaid.mermaidAPI.render('cfg', text); } catch { /* expected */ }
  return JSON.parse(JSON.stringify(mermaid.mermaidAPI.getConfig()));
}

// A kind that needs a fresh Mermaid per file: this process, run again with
// GEN_ONE set, reads that one file and prints the fixture (or {skip: true}).
if (process.env.GEN_ONE) {
  const k = kinds.find((x) => x.kind === process.env.GEN_KIND);
  const text = fs.readFileSync(process.env.GEN_ONE, 'utf8');
  let r;
  try {
    const cfg = k.config ? await configOf(text) : null;
    const d = await mermaid.mermaidAPI.getDiagramFromText(text);
    if (!k.accept(d.type)) {
      r = { skip: true };
    } else {
      r = k.project(d);
      if (k.config) r.config = k.config(cfg);
    }
  } catch (e) {
    r = { ok: false, error: String(e.message).split('\n')[0] };
  }
  process.stdout.write(JSON.stringify(r));
  process.exit(0);
}

let written = 0;
const only = process.argv.slice(2);
for (const { kind, dirs, accept, project: proj, config, isolate } of kinds) {
  if (only.length && !only.includes(kind)) continue;
  for (const { dir, all } of dirs) {
    const src = path.join(corpus, dir);
    const out = path.join(confRoot, kind, dir);
    fs.rmSync(out, { recursive: true, force: true });
    for (const f of fs.readdirSync(src).filter((f) => f.endsWith('.mmd')).sort()) {
      const text = fs.readFileSync(path.join(src, f), 'utf8');
      let r;
      if (isolate) {
        r = JSON.parse(execFileSync(process.execPath, [fileURLToPath(import.meta.url)], {
          env: { ...process.env, GEN_ONE: path.join(src, f), GEN_KIND: kind },
          encoding: 'utf8',
          maxBuffer: 1 << 26,
        }));
        if (r.skip || (r.ok === false && !all)) continue;
        fs.mkdirSync(out, { recursive: true });
        fs.writeFileSync(path.join(out, f.replace(/\.mmd$/, '.json')), JSON.stringify(r, null, 1) + '\n');
        written++;
        continue;
      }
      try {
        // A kind with options is parsed under the configuration its own text
        // sets, since a database reads its defaults when it is cleared.
        const cfg = config ? await configOf(text) : null;
        const d = await mermaid.mermaidAPI.getDiagramFromText(text);
        if (!accept(d.type)) continue;
        r = proj(d);
        if (config) r.config = config(cfg);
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
