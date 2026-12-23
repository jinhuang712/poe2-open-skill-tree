# /// script
# requires-python = ">=3.11"
# dependencies = ["pillow"]
# ///
"""Read which passives are lit in a screenshot of the passive tree.

  uv run read_tree.py shot.webp --anchor 灵巧之手=179,688 --anchor 坏死切除=656,370 --anchor 精确要点=833,1434 \\
      --anchor 诡计面纱=536,788 --expect 'increased Evasion Rating=252' --expect 'increased Attack Damage=151'

An anchor is a passive that you recognise and its pixel in the original image. Give four or more, far apart.
An expected total is a number that the screenshot shows beside the tree, without the part of the ascendancy.
The output names the doubtful passives. Look at these in the screenshot, or give more expected totals.
"""
import argparse
import collections
import itertools
import json
import pathlib
import statistics

from PIL import Image

import passives

GOLD = (165, 145, 85)  # the least red, green and blue of a lit frame or line
LIT_SHARE = 0.004  # the share of gold pixels that marks a passive as lit
NOTABLE_RADIUS, SMALL_RADIUS = 87, 54  # in tree units
REACH = 2  # pixels between the computed and the real place, because a person reads an anchor roughly
FEWEST_ANCHORS = 4
WORST_ERROR = 4  # pixels; a larger error at an anchor means a wrong anchor


def fit(pairs):
    """Return scale and offset of the straight line through (tree coordinate, pixel) pairs."""
    line = statistics.linear_regression(*zip(*pairs, strict=True))
    return line.slope, line.intercept


def parse_anchors(tree, texts):
    """Turn NAME=X,Y into {passive: (x, y)}."""
    anchors = {}
    for text in texts:
        name, pixel = text.rsplit("=", 1)
        x, y = pixel.split(",")
        anchors[tree.lookup(name)] = (float(x), float(y))
    return anchors


class Gold:
    """The gold pixels of a screenshot, summed so that any square is counted at once."""
    def __init__(self, path):
        image = Image.open(path).convert("RGB")
        self.width, self.height = image.size
        data = image.tobytes()
        gold = [r > GOLD[0] and g > GOLD[1] and b > GOLD[2] and r >= b
                for r, g, b in zip(data[::3], data[1::3], data[2::3], strict=True)]
        self.sums = [[0] * (self.width + 1)]
        for start in range(0, len(gold), self.width):
            row = itertools.accumulate(gold[start:start + self.width], initial=0)
            self.sums.append([above + here for above, here in zip(self.sums[-1], row, strict=True)])

    def share(self, x, y, radius):
        """Return the share of gold in the square around a place, or 0 where the square leaves the image."""
        left, top, side = round(x) - radius, round(y) - radius, 2 * radius + 1
        if left < 0 or top < 0 or left + side > self.width or top + side > self.height:
            return 0
        low, high = self.sums[top], self.sums[top + side]
        return (high[left + side] - high[left] - low[left + side] + low[left]) / side ** 2


def shifted(line, values):
    """Yield the line of one axis, moved and stretched by half pixels up to REACH."""
    middle, half = (max(values) + min(values)) / 2, (max(values) - min(values)) / 2
    for stretch, shift in itertools.product(range(-REACH, REACH + 1), range(-2 * REACH, 2 * REACH + 1)):
        scale = line[0] + stretch / 2 / half
        yield scale, line[1] + (line[0] - scale) * middle + shift / 2


def readings(tree, gold, lines):
    """Count the connected sets of lit passives over all small corrections of the position."""
    places = {i: tree.position(i) for i in tree.distance}
    units = {i: NOTABLE_RADIUS if tree.major(i) else SMALL_RADIUS for i in places}

    def lit(i, x_line, y_line, reach=0):
        x, y = (line[0] * place + line[1] for line, place in zip((x_line, y_line), places[i], strict=True))
        steps, radius = range(-reach, reach + 1), round(units[i] * x_line[0])
        return any(gold.share(x + dx, y + dy, radius) > LIT_SHARE for dx in steps for dy in steps)
    near = [i for i in places if lit(i, *lines, reach=2 * REACH)]
    found = collections.Counter()
    for x_line, y_line in itertools.product(*(list(shifted(lines[k], [places[i][k] for i in near])) for k in (0, 1))):
        found[frozenset(i for i in near if lit(i, x_line, y_line)) | {tree.start}] += 1
    return collections.Counter({points: n for points, n in found.items() if tree.connected(points)})


def matches(tree, points, expected):
    """Tell whether the totals of the points equal the expected totals."""
    sums = {text.strip(" %"): value for text, value in passives.totals(tree, points)}
    return all(sums.get(text, 0) == value for text, value in expected.items())


def read(tree, path, anchors, expected=None):
    """Return the most frequent reading, the doubtful passives, and the largest error at an anchor in pixels.

    A passive is doubtful when some readings that fit hold it and others do not. Its value is the share that holds it.
    """
    where = {i: tree.position(i) for i in anchors}
    lines = [fit([(where[i][axis], anchors[i][axis]) for i in anchors]) for axis in (0, 1)]
    error = max(abs(lines[axis][0] * where[i][axis] + lines[axis][1] - anchors[i][axis]) for i in anchors for axis in (0, 1))
    found = readings(tree, Gold(path), lines)
    fitting = collections.Counter({points: n for points, n in found.items() if matches(tree, points, expected or {})})
    if not fitting:
        raise SystemExit(f"no reading fits: {len(found)} connected readings, largest anchor error {error:.1f} px; check the anchors")
    votes = collections.Counter()
    for points, n in fitting.items():
        votes.update(dict.fromkeys(points, n))
    doubtful = {i: n / fitting.total() for i, n in votes.items() if n < fitting.total()}
    return set(max(fitting, key=lambda points: (fitting[points], sorted(points)))), doubtful, error


def report(tree, lit, doubtful, error, plan=None):
    """Describe a reading as lines of text."""
    yield f"{len(lit) - 1} points, largest anchor error {error:.1f} px"
    if error > WORST_ERROR:
        yield "WRONG ANCHOR: check the names and the pixels"
    for i in sorted(doubtful, key=lambda i: abs(doubtful[i] - .5)):
        yield f"  doubtful, {'lit' if i in lit else 'dark'} here: {tree.label(i)}: {tree.stats(i)}"
    for text, value in passives.totals(tree, lit):
        yield f"  {value:g}{text}"
    if plan:
        yield from passives.difference(tree, passives.solve_plan(plan)[1][-1][1], lit)
    yield "ids: " + json.dumps([f"#{i}" for i in sorted(lit - {tree.start}, key=int)])


def main():
    """Parse the command line and print the reading."""
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("image")
    parser.add_argument("--anchor", action="append", required=True, metavar="NAME=X,Y")
    parser.add_argument("--expect", action="append", default=[], metavar="EFFECT=TOTAL")
    parser.add_argument("--class", dest="class_name", default="Shadow")
    parser.add_argument("--plan", help="compare with the last stage of this plan")
    args = parser.parse_args()
    tree = passives.Tree(args.class_name)
    anchors = parse_anchors(tree, args.anchor)
    if len(anchors) < FEWEST_ANCHORS:
        parser.error(f"give {FEWEST_ANCHORS} anchors or more")
    expected = {text: float(value) for text, value in (e.rsplit("=", 1) for e in args.expect)}
    plan = json.loads(pathlib.Path(args.plan).read_text(encoding="utf-8")) if args.plan else None
    print("\n".join(report(tree, *read(tree, args.image, anchors, expected), plan)))


if __name__ == "__main__":
    main()
