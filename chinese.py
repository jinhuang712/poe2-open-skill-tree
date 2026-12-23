"""Simplified Chinese names and effects of the passives, from data/chinese.json."""
import functools
import json

import files

MOST_LINES = 7  # that one effect takes in the tree


@functools.cache
def table():
    """Return {"names": {English: Chinese}, "effects": {English lines: Chinese lines}}."""
    return json.loads((files.DATA / "chinese.json").read_text(encoding="utf-8"))


def name(english):
    """Return the Chinese name of a passive, class or ascendancy, or the English name when none is known."""
    return table()["names"].get(english.strip(), english.strip())


def pieces(lines, find):
    """Join lines until find knows them, because the tree breaks a long effect into lines. Yield (text, what find gave)."""
    at = 0
    while at < len(lines):
        size = next((n for n in range(MOST_LINES, 0, -1) if at + n <= len(lines) and find("\n".join(lines[at:at + n]))), 1)
        text = "\n".join(lines[at:at + size])
        yield text, find(text)
        at += size


def effects(english):
    """Return the Chinese lines for the effects of one passive. A line without a translation stays English."""
    return [cn or en for en, cn in pieces(english, table()["effects"].get)]
