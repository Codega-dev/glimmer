#!/usr/bin/env python3
"""Add the macOS keyboard symbols to glimmer's bundled Geist cuts.

Run the two steps in order (from anywhere; paths are relative to this file):

    python3 add_key_symbols.py subset   # Inter 4.1 -> InterKeySymbols.ttf
    python3 add_key_symbols.py merge    # InterKeySymbols.ttf -> Geist*.ttf

`subset` downloads Inter 4.1's InterVariable.ttf (verifying the zip's SHA-256),
instances it at wght=400 and keeps only the keyboard symbols. The result,
InterKeySymbols.ttf, is committed so `merge` is repeatable without the
network. `merge` appends each symbol Geist does not already map to both Geist
cuts, scaled from Inter's 2048 upem to Geist's 1000 upem, with an empty gvar
entry and a zero HVAR delta so the symbols do not vary with weight.

Requires fontTools 4.69.1 (`python3 -m pip install fonttools==4.69.1`).
"""

import argparse
import hashlib
import io
import sys
import tempfile
import urllib.request
import zipfile
from pathlib import Path

INTER_URL = "https://github.com/rsms/inter/releases/download/v4.1/Inter-4.1.zip"
INTER_ZIP_SHA256 = "9883fdd4a49d4fb66bd8177ba6625ef9a64aa45899767dde3d36aa425756b11e"
INTER_MEMBER = "InterVariable.ttf"

# The symbols shortcut text shows on a Mac, in the order they were checked.
# Geist already draws the arrows and a few others; the merge only adds the rest.
KEY_SYMBOLS = [
    0x2318,  # ⌘ place of interest
    0x2325,  # ⌥ option
    0x2303,  # ⌃ control
    0x21E7,  # ⇧ shift
    0x232B,  # ⌫ delete
    0x2326,  # ⌦ forward delete
    0x238B,  # ⎋ escape
    0x21A9,  # ↩ return
    0x21E5,  # ⇥ tab
]

HERE = Path(__file__).resolve().parent
SUBSET_PATH = HERE / "InterKeySymbols.ttf"
GEIST_CUTS = [
    HERE.parent / "Geist-Variable.ttf",
    HERE.parent / "Geist-Italic-Variable.ttf",
]


def _sha256(path):
    digest = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            digest.update(chunk)
    return digest.hexdigest()


def _inter_ttf(zip_path):
    """Return InterVariable.ttf bytes, after checking the release zip's hash."""
    got = _sha256(zip_path)
    if got != INTER_ZIP_SHA256:
        sys.exit(f"{zip_path}: SHA-256 {got} != recorded {INTER_ZIP_SHA256}")
    with zipfile.ZipFile(zip_path) as archive:
        return archive.read(INTER_MEMBER)


def subset(args):
    from fontTools.subset import Options, Subsetter
    from fontTools.ttLib import TTFont
    from fontTools.varLib.instancer import instantiateVariableFont

    with tempfile.TemporaryDirectory() as tmp:
        if args.zip:
            zip_path = Path(args.zip)
        else:
            zip_path = Path(tmp) / "Inter-4.1.zip"
            urllib.request.urlretrieve(INTER_URL, zip_path)
        font = TTFont(io.BytesIO(_inter_ttf(zip_path)))

    # wght=400 as specified; any other axis (Inter 4.1 also has opsz) is pinned
    # at its default so the subset is static source data with no gvar to carry.
    locations = {axis.axisTag: axis.defaultValue for axis in font["fvar"].axes}
    locations["wght"] = 400
    font = instantiateVariableFont(font, locations)

    options = Options()
    options.glyph_names = True
    options.hinting = False
    options.layout_features = []
    options.notdef_glyph = True
    options.notdef_outline = True
    options.recalc_bounds = True
    subsetter = Subsetter(options=options)
    subsetter.populate(unicodes=KEY_SYMBOLS)
    subsetter.subset(font)
    font.save(SUBSET_PATH)
    print(f"wrote {SUBSET_PATH}")


def _flatten(font, name):
    """Draw a glyph (decomposing components) into a fresh simple glyf glyph."""
    from fontTools.pens.ttGlyphPen import TTGlyphPen

    pen = TTGlyphPen(font.getGlyphSet())
    font.getGlyphSet()[name].draw(pen)
    return pen.glyph()


def _scale_glyph(glyph, scale):
    from fontTools.misc.roundTools import otRound
    from fontTools.ttLib.tables._g_l_y_f import GlyphCoordinates

    glyph.coordinates = GlyphCoordinates(
        [(otRound(x * scale), otRound(y * scale)) for x, y in glyph.coordinates]
    )
    # Inter's hinting assumes Inter's upem; drop it rather than carry it over.
    glyph.program.fromBytecode(b"")


def _zero_delta_index(var_store):
    """A delta-set index whose every region delta is zero."""
    for outer, var_data in enumerate(var_store.VarData):
        for inner, item in enumerate(var_data.Item):
            if all(delta == 0 for delta in item):
                return (outer << 16) | inner

    from copy import deepcopy

    zero = deepcopy(var_store.VarData[0])
    zero.Item = [[0] * len(zero.Item[0])]
    zero.ItemCount = 1
    var_store.VarData.append(zero)
    return ((len(var_store.VarData) - 1) << 16) | 0


def _merge_cut(path, subset):
    from fontTools.misc.roundTools import otRound
    from fontTools.ttLib import TTFont

    font = TTFont(path)
    subset_cmap = subset.getBestCmap()
    upem = font["head"].unitsPerEm
    scale = upem / subset["head"].unitsPerEm
    cmap = font.getBestCmap()
    glyf = font["glyf"]
    hmtx = font["hmtx"]
    # Decompile the glyph-order-indexed tables before the order grows: they
    # read the order once, and a later read would see the added names.
    gvar = font["gvar"]
    gvar.ensureDecompiled()
    hvar = font["HVAR"]
    hvar.ensureDecompiled()

    pending = []
    for cp in KEY_SYMBOLS:
        if cp in cmap:
            continue
        name = f"uni{cp:04X}"
        if name in font.getGlyphOrder():
            continue
        source = subset_cmap.get(cp)
        if source is None:
            sys.exit(f"{SUBSET_PATH}: no glyph for U+{cp:04X}")
        glyph = _flatten(subset, source)
        _scale_glyph(glyph, scale)
        glyph.recalcBounds(glyf)
        advance, _ = subset["hmtx"][source]
        pending.append((cp, name, glyph, otRound(advance * scale)))

    if not pending:
        print(f"{path}: already has every key symbol")
        return

    # Extend the order in place: glyf shares the list and appends to it on
    # assignment, so extending it once here keeps glyf, hmtx and the font in
    # step (a second setGlyphOrder with the names would duplicate them).
    order = font.getGlyphOrder()
    order.extend(name for _, name, _, _ in pending)
    font.setGlyphOrder(order)
    glyf.glyphOrder = order

    added = []
    for cp, name, glyph, advance in pending:
        glyf[name] = glyph
        hmtx.metrics[name] = (advance, glyph.xMin)
        added.append((cp, name))

    for table in font["cmap"].tables:
        if table.isUnicode():
            for cp, name in added:
                table.cmap[cp] = name

    for _, name in added:
        gvar.variations[name] = []

    hvar_table = hvar.table
    zero = _zero_delta_index(hvar_table.VarStore)
    for attr in ("AdvWidthMap", "LsbMap", "RsbMap"):
        mapping = getattr(hvar_table, attr, None)
        if mapping is not None:
            for _, name in added:
                mapping.mapping[name] = zero

    font.save(path)
    print(f"{path}: added {', '.join(name for _, name in added)}")


def merge(args):
    from fontTools.ttLib import TTFont

    subset = TTFont(SUBSET_PATH)
    for path in GEIST_CUTS:
        _merge_cut(path, subset)


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    sub = parser.add_subparsers(dest="command", required=True)
    p_subset = sub.add_parser("subset", help="build InterKeySymbols.ttf from Inter 4.1")
    p_subset.add_argument(
        "--zip", help="an already downloaded Inter-4.1.zip (else it is fetched)"
    )
    p_subset.set_defaults(func=subset)
    p_merge = sub.add_parser("merge", help="merge InterKeySymbols.ttf into both Geist cuts")
    p_merge.set_defaults(func=merge)
    args = parser.parse_args()
    args.func(args)


if __name__ == "__main__":
    main()
