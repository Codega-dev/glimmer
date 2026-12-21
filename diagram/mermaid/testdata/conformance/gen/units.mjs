// Writes the unit fixtures of the gantt model's date arithmetic, from the
// libraries Mermaid 12.4.1 uses (dayjs with customParseFormat, advancedFormat
// and isoWeek; d3-time-format) and the engine's Date:
//
//   TZ=UTC node units.mjs
//
// ../../../../testdata/gantt_dayjs.json: strict parses `[format, text, iso|null]`
// at the clock `2030-06-15`, formats `[iso, format, text|null]` (null where dayjs
// throws), `Date` parses `[text, iso|null]`, and `add` results
// `[iso, value, unit, iso|null]`. ../../../../testdata/gantt_axis_d3.json:
// `[ms, specifier, text]`. Output is deterministic.
process.env.TZ = 'UTC';
const FIXED = Date.UTC(2030, 5, 15, 9, 30, 0);
const RealDate = Date;
globalThis.Date = class extends RealDate {
  constructor(...a) { if (a.length === 0) super(FIXED); else super(...a); }
  static now() { return FIXED; }
};
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';
import dayjs from 'dayjs';
import isoWeek from 'dayjs/plugin/isoWeek.js';
import customParseFormat from 'dayjs/plugin/customParseFormat.js';
import advancedFormat from 'dayjs/plugin/advancedFormat.js';
import { timeFormat } from 'd3-time-format';
dayjs.extend(isoWeek);
dayjs.extend(customParseFormat);
dayjs.extend(advancedFormat);

const out = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', '..', '..', '..', 'testdata');
const iso = (d) => (d instanceof RealDate && !isNaN(d) ? d.toISOString() : null);

const parses = [];
const pf = {
  'YYYY-MM-DD': ['2014-01-01', '2014-1-1', '2014-13-01', '2014-02-29', '2016-02-29', '2014-01-01 ', '0050-01-01', '9999-12-31', ' 2014-01-01', '2014-01-32'],
  'YYYY-MM-DD HH:mm': ['2014-01-01 10:30', '2014-01-01 24:00', '2014-01-01 23:60', '2014-01-01 7:05'],
  'YYYY-MM-DDTHH:mm:ss': ['2014-01-01T10:30:15', '2014-01-01 10:30:15', '2014-01-01T10:30:60'],
  'YYYY-MM-DD[T]HH:mm': ['2014-01-01T10:30'],
  'DD/MM/YYYY': ['01/02/2014', '1/2/2014', '31/04/2014', '29/02/2016', '29/02/2015', '01/02/14'],
  'MM-DD-YY': ['01-02-14', '01-02-68', '01-02-69', '01-02-00'],
  'M/D/YY': ['1/2/14', '12/31/99'],
  'MMM D, YYYY': ['Jan 1, 2014', 'Feb 29, 2016', 'Foo 1, 2014', 'jan 1, 2014', 'Dec 31, 1999'],
  'MMMM Do YYYY': ['January 1st 2014', 'March 22nd 2014', 'March 3rd 2014', 'March 4th 2014', 'March 11th 2014', 'March 1th 2014', 'March 31st 2014'],
  'HH:mm': ['10:30', '00:00', '23:59', '24:00', '9:05'],
  'h:mm A': ['10:30 AM', '12:00 AM', '12:00 PM', '1:05 PM', '13:00 PM', '10:30 am'],
  'h:mm a': ['10:30 am', '12:00 am', '1:05 pm', '10:30 AM'],
  'hh:mm:ss.SSS': ['10:30:15.123', '10:30:15.12'],
  'YYYYMMDD': ['20140101', '2014011', '201401011'],
  'YY-M-D': ['14-1-1', '14-01-01', '99-12-31'],
  'x': ['0', '1000', '1400000000000', '-5', 'abc', '12.5', ''],
  'X': ['0', '1400000000', 'abc', '1.5'],
  'YYYY-MM-DD HH:mm:ss.SSS': ['2014-01-01 10:30:15.123', '2014-01-01 10:30:15.12'],
  'YYYY-MM-DD S': ['2014-01-01 5'],
  'Q YYYY': ['1 2014', '3 2014', '5 2014', '4 2014'],
  'YYYY-MM-DD Z': ['2014-01-01 +05:30', '2014-01-01 +00:00', '2014-01-01 Z', '2014-01-01 -08:00'],
  'YYYY-MM-DD ZZ': ['2014-01-01 +0530', '2014-01-01 +0000'],
  's': ['0', '5', '59', '60'],
  'ss': ['00', '5', '59'],
  'mm:ss': ['10:20', '60:00'],
  'YYYY': ['2014', '14', '20140', '0000', '-001'],
  'YYYY-MM': ['2014-05', '2014-13', '2014-00'],
  'D': ['1', '15', '32', '0'],
  'M': ['1', '12', '13'],
  'MMM': ['Jan', 'Dec', 'Foo'],
  'L': ['01/02/2014'],
  'LT': ['10:30 AM'],
  'YYYY-MM-DD dddd': ['2014-01-01 Wednesday', '2014-01-01 Tuesday'],
  '[Day] D': ['Day 5'],
  'wo': ['1st'],
  'w': ['5'],
  'YYYY-MM-DD W': ['2014-01-01 1'],
  'GGGG [W]WW': ['2014 W01'],
  'DD MMM YYYY': ['01 Jan 2014', '1 Jan 2014'],
  'k': ['5'],
  'A': ['PM', 'AM'],
  'YYYY-MM-DD HH': ['2014-01-01 10', '2014-01-01 1'],
  '': ['2014-01-01'],
  'YYYY.MM.DD': ['2014.01.01'],
  'YYYY_MM_DD': ['2014_01_01'],
  'DD-MM-YYYY HH:mm': ['03-01-2014 10:00'],
  'z': ['x'],
  'zzz': ['x'],
};
for (const [f, texts] of Object.entries(pf)) for (const t of texts) {
  let r = null;
  try { r = iso(dayjs(t, f, true).isValid() ? dayjs(t, f, true).toDate() : new RealDate(NaN)); } catch { r = null; }
  parses.push([f, t, r]);
}

const formats = [];
const fdates = ['2014-01-01T00:00:00.000Z', '2016-02-29T13:05:09.007Z', '2020-12-31T23:59:59.999Z', '2021-01-03T08:00:00.000Z', '2024-07-04T12:00:00.000Z', '2015-01-04T00:00:00.000Z', '0050-05-06T07:08:09.010Z', '1999-03-07T00:30:00.000Z'];
const fspecs = ['YYYY-MM-DD', 'YY', 'M/D', 'MMM', 'MMMM', 'dddd', 'ddd', 'dd', 'd', 'HH:mm:ss.SSS', 'h:mm A', 'hh:mm a', 'a', 'Q', 'Do', 'MMMM Do, YYYY', 'W WW', 'GGGG', 'k kk', 'X', 'x', 'Z', 'ZZ', '[literal] D', 'YYYY-MM-DDTHH:mm:ssZ', '', 'Y YYY', 'S', 'wo', 'w', 'ww', 'gggg', 'z', 'zzz', 'DDD', 'MMMMM', 'YYYYY'];
for (const d of fdates) for (const s of fspecs) {
  // dayjs' week arithmetic is wrong for the years 0 to 99 (it builds them with
  // setFullYear on a 1900 date); nothing to copy there.
  if (new RealDate(d).getUTCFullYear() < 100 && /[WG]/.test(s)) continue;
  let r = null;
  try { r = dayjs(new RealDate(d)).format(s); } catch { r = null; }
  formats.push([d, s, r]);
}

const dates = [];
const dtexts = ['2014-01-01', '2014-02-30', '2014-02-31', '2014-02-32', '2014-13-01', '2014', '2014-05', '202304', '202-12-01', '2014/01/01', '1/2/2014', '2014-1-1', '2014-01-01 10:00', '2014-01-01T10:00', '2014-01-01T10:00:30.5', '2014-01-01T10:00Z', '2014-01-01T10:00+05:30', 'Jan 1 2014', '1 Jan 2014', 'January 1, 2014', 'Jan 1, 2014 10:30 PM', 'Tue Jan 07 2014', '20140101', '3d', '', '  ', '10:00', 'abc', '2014-01-01 10:00:00.123', '1e3', '12', '0', '-1', '99', '100', '1000', '2014-01-01T25:00', '2014-1-01', '14-01-01', '01-02-2014', '2014.01.01', '1.2.2014', '+002014-01-01', '2014-01-01 GMT', '2014-01-01 UTC', '2014-01-01 EST', '1/2', '2014-01-01T10', '10 Jan', 'Jan 2014', '2014 Jan 1', 'Mon, 01 Jan 2014 00:00:00 GMT', '2014-01-01T10:00:00.1234', '24:00', '2014-01-01T24:00', '2014-01-01 Tuesday', 'Foo Jan 1 2014', 'Jan 1 2014 Foo', 'Tuesday 2014-01-01', 'Jan 1 2014 PM', 'a1', 'After a1', 'Foo 1', 'Foo 13', '1 Foo', 'Jan. 1, 2014', 'Sept 1 2014', 'Janu 1 2014', 'Ja 1 2014', '2014-01-01 10:30:15 +0100', '2014-01-01 10:30 GMT+0100', '2014-01-01T10:30:15+0100', '2014-01-01 12:30 AM', '2014-01-01 13:30 PM', '1/2/14', '1/2/49', '1/2/50', '2/30/2014', '13/1/2014', 'Jan 1 14', 'Jan 32 2014', 'Jan 1 99', '32 Jan 2014', '1 2 3', '2014 1 1', '32', '50', '999', '0001', '10000', '1.5'];
for (const t of dtexts) { const d = new RealDate(t); dates.push([t, iso(d)]); }

const adds = [];
const starts = ['2014-01-31T00:00:00.000Z', '2016-02-29T00:00:00.000Z', '2014-12-31T10:30:00.000Z', '2013-03-31T00:00:00.000Z', '2014-01-01T00:00:00.000Z'];
const vals = [0, 1, 1.5, 0.4, 0.5, 2.5, 10, 0.0001, 12, 0.07, 1.9, 100000, 1e12];
for (const s of starts) for (const u of ['y', 'M', 'w', 'd', 'h', 'm', 's', 'ms']) for (const v of vals) {
  const r = dayjs(new RealDate(s)).add(v, u);
  adds.push([s, v, u, r.isValid() ? iso(r.toDate()) : null]);
}

fs.mkdirSync(out, { recursive: true });
fs.writeFileSync(path.join(out, 'gantt_dayjs.json'), JSON.stringify({ parses, formats, dates, adds }) + '\n');

const d3 = [];
const dd = ['2014-01-01T00:00:00.000Z', '2016-02-29T13:05:09.007Z', '2020-12-31T23:59:59.999Z', '2021-01-03T08:00:00.000Z', '2024-07-04T12:00:00.000Z', '2015-01-04T00:00:00.000Z', '2018-12-31T00:00:00.000Z', '2021-01-01T00:00:00.000Z', '1999-03-07T00:30:00.000Z'];
const specs = ['%Y-%m-%d', '%d/%m', '%b %d', '%B %-d, %Y', '%a %A', '%H:%M:%S.%L', '%I:%M %p', '%-I%p', '%j', '%e', '%_d|%-m|%0d', '%U %W %V', '%G-%g', '%y', '%u %w', '%q', '%Q', '%s', '%f', '%Z', '%c', '%x', '%X', '%%', '%k', '%', 'a%', '%-', '%_H', '%Y%m%d%H%M%S', '%A, %B %d, %Y at %-I:%M %p', 'week %V of %G', 'x'];
for (const d of dd) for (const s of specs) d3.push([new RealDate(d).getTime(), s, timeFormat(s)(new RealDate(d))]);
fs.writeFileSync(path.join(out, 'gantt_axis_d3.json'), JSON.stringify(d3) + '\n');
console.log(`wrote ${parses.length} parses, ${formats.length} formats, ${dates.length} dates, ${adds.length} adds, ${d3.length} axis formats`);
