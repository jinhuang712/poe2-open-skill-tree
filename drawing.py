"""Draw a plan as SVG and PNG, for a guide."""
import html
import pathlib

import files

FONT = "PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, sans-serif"


def place_label(point, extent, boxes, points, edges):
    """Choose the side of a point where its label hides the fewest labels and points."""
    (x, y), (width, size), choices = point, extent, []
    for left, base in ((x - width / 2, y - size * .75 - 40), (x - width / 2, y + size * 1.1 + 80),
                       (x + size * .4 + 90, y + size * .35), (x - size * .4 - 90 - width, y + size * .35)):
        box = (left, base - size * .85, left + width, base + size * .2)
        clash = 10 * sum(box[2] > b[0] and box[0] < b[2] and box[3] > b[1] and box[1] < b[3] for b in boxes)
        clash += sum(box[0] - 40 < px < box[2] + 40 and box[1] - 40 < py < box[3] + 40 for px, py in points)
        choices.append((clash + 5 * (box[0] < edges[0] or box[2] > edges[1]), left, base, box))
    return min(choices)[1:]


def draw(tree, stages, highlight, out):
    """Draw stages, each a set of points holding the previous one, as SVG and PNG."""
    colors, core = ["#e6c98f", "#b79cf0", "#7fb2f0", "#f09c9c"], "#6fd3c1"
    where = {i: tree.position(i) for i in tree.usable}
    last = stages[-1]
    xs, ys = [where[i][0] for i in last], [where[i][1] for i in last]
    x0, x1, y0, y1 = min(xs) - 700, max(xs) + 700, min(ys) - 700, max(ys) + 700
    w, h, size = x1 - x0, y1 - y0, (x1 - x0) / 76
    shown = {i for i, (x, y) in where.items() if x0 < x < x1 and y0 < y < y1}
    def stage(*ids):
        return next((k for k, s in enumerate(stages) if all(i in s for i in ids)), None)
    svg = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{x0} {y0} {w} {h}">',
           f'<rect x="{x0}" y="{y0}" width="{w}" height="{h}" fill="#14181d"/>']
    for i in shown:
        for j in tree.links[i] & shown:
            if i < j:
                k, (ax, ay), (bx, by) = stage(i, j), where[i], where[j]
                svg.append(f'<line x1="{ax:.0f}" y1="{ay:.0f}" x2="{bx:.0f}" y2="{by:.0f}" '
                           f'stroke="{"#2b333c" if k is None else colors[k]}" stroke-width="{12 if k is None else 34}"/>')
    for i in shown:
        fill, radius = "#3a444f", 75 if tree.major(i) else 38
        if i == tree.start:
            fill, radius = "#f3efe6", 130
        elif i in highlight:
            fill = core
        elif i in last:
            fill = colors[stage(i)]
        svg.append(f'<circle cx="{where[i][0]:.0f}" cy="{where[i][1]:.0f}" r="{radius}" fill="{fill}"/>')
    boxes = []
    for i in sorted((i for i in last if i == tree.start or tree.major(i) or tree.socket(i)), key=lambda i: where[i][1]):
        text, (x, y) = "起点" if i == tree.start else tree.label(i), where[i]
        width = sum(size if ord(c) > 255 else size * .55 for c in text)
        left, base, box = place_label((x, y), (width, size), boxes, [where[j] for j in last], (x0, x1))
        boxes.append(box)
        svg.append(f'<text x="{left:.0f}" y="{base:.0f}" font-family="{FONT}" font-size="{size:.0f}" font-weight="600" '
                   f'fill="{core if i in highlight else "#f3efe6"}" stroke="#14181d" stroke-width="{size * .22:.0f}" '
                   f'paint-order="stroke">{html.escape(text)}</text>')
    out = pathlib.Path(out).with_suffix(".svg")
    out.write_text("\n".join(svg + ["</svg>"]), encoding="utf-8")
    out = out.resolve()
    files.run(["rsvg-convert", "-w", "2000", "-o", out.with_suffix(".png"), out], f"画 PNG 要用它；SVG 已经写到 {out}。macOS：brew install librsvg")
