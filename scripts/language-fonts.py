#!/usr/bin/env python3
"""Makes fonts/names: the Noto fonts cut down to the languages' own names.

Settings lists every language in its own script. These fonts draw that
list, so opening it doesn't parse the full fonts. Run it again after
changing uiLanguages in internal/settings/choices.go; it needs fonttools.
"""
import pathlib
import re

from fontTools import subset

root = pathlib.Path(__file__).resolve().parent.parent
choices = (root / "internal/settings/choices.go").read_text(encoding="utf-8")
table = choices.split("var uiLanguages")[1].split("\n}\n")[0]
wanted = {ord(c) for name in re.findall(r'\{"([^"]+)", "', table) for c in name}
# What the interface's own fonts lack.
wanted = {c for c in wanted if 0x530 <= c < 0x1E00 or c >= 0x2E80}

out = root / "fonts/names"
out.mkdir(exist_ok=True)
for path in sorted((root / "fonts").glob("*.ttf")):
    if path.name in ("NotoSans-Regular.ttf", "NotoNastaliqUrdu-Regular.ttf"):
        continue  # their characters are in the other fonts too
    options = subset.Options(hinting=False, drop_tables=["meta"])
    font = subset.load_font(str(path), options)
    chars = wanted & set(font.getBestCmap())
    if not chars:
        continue
    cut = subset.Subsetter(options)
    cut.populate(unicodes=chars)
    cut.subset(font)
    subset.save_font(font, str(out / path.name), options)
