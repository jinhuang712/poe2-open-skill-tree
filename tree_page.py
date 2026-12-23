"""Write a plan as one HTML file that works offline and looks like the passive tree of the game.

The parts of the page are in web/, and the art and the text in data/.
"""
import base64
import html
import json
import re
import sys

import files
import passives
import shapes

WEB = files.ROOT / "web"
ART = files.DATA / "art"
PARTS = ("tree.js", "map.js", "sheets.js", "dom.js", "stages.js", "panel.js")
MODULE = re.compile(r"(?m)^import .*\n|^export (?=\w)")  # the page holds all parts in one script
PLAN = re.compile(r'<script type="application/json" id="plan">(.*?)</script>', re.S)


def steps(tree, solved):
    """Yield (stage, group, wanted passive, points in the order of play)."""
    done = {tree.start}
    for k, (stage, taken, _) in enumerate(solved):
        for group in stage["groups"]:
            goals = {tree.lookup(n) for n in group["take"]} - done
            while goals:
                _, parent, goal = tree.search(done, goals, taken)
                path = [goal]
                while parent[path[-1]] not in done:
                    path.append(parent[path[-1]])
                done |= set(path)
                goals -= done
                yield k, group["name"], goal, path[::-1]


def points(spec, tree, solved):
    """Return the points of the plan in the order of play, the way that the page saves them."""
    order, core, mine = list(steps(tree, solved)), {tree.lookup(n) for n in spec.get("highlight", [])}, tree.ascendancy
    choices = {i: list(mine.options(i)).index(mine.choose(i)) for i in mine.taken if mine.choose(i)} if mine else {}
    return {
        "title": spec.get("title", "天赋树"), "class": spec["class"], "ascendancyName": mine.name if mine else "",
        "ordered": spec.get("ordered", True),
        "stages": [{"name": s["name"], "budget": s["budget"], "end": len(taken) - 1} for s, taken, _ in solved],
        "points": [[int(i), group, int(i == goal) + 2 * int(i in core)] for _, group, goal, path in order for i in path],
        "ascendancy": [int(i) for i in mine.taken] if mine else [], "choices": choices,
    }


def image(name):
    """Return an image as the page holds it."""
    return "data:image/webp;base64," + base64.b64encode((ART / f"{name}.webp").read_bytes()).decode()


def gallery():
    """Return the art of all characters."""
    atlas, inner = json.loads((ART / "atlas.json").read_text(encoding="utf-8")), shapes.library()["ascendancies"]
    return {
        "images": {k: image(v) for k, v in {"tree": "tree", "glow": "glow", "ring": "ring", "marker": "marker"}.items()},
        **{k: atlas[k] for k in ("lines", "tree", "glow")},
        "portraits": {name: image(f"portrait-{name}") for name in (*shapes.library()["classes"], *inner)},
        "sheets": {name: [image(name), atlas[name]] for name in inner},
    }


def art(class_name, ascendancy=None):
    """Return the atlas and the images that one character needs."""
    whole = gallery()
    sheet, places = whole["sheets"].get(ascendancy, (None, {}))
    images = {**whole["images"], "portrait": whole["portraits"][ascendancy or class_name], **({"ascendancy": sheet} if sheet else {})}
    return {"images": images, **{k: whole[k] for k in ("lines", "tree", "glow")}, "ascendancy": places}


def interface():
    """Return the art of the panels as variables for the stylesheet."""
    lines = (f"  --{path.stem}: url({image(path.stem)});" for path in sorted(ART.glob("ui-*.webp")))
    return "\n".join((":root {", *lines, "}\n"))


def styles(*names):
    """Return some stylesheets of web/ as one text."""
    return "".join((WEB / name).read_text(encoding="utf-8") for name in names)


def fill(name, parts):
    """Return a file of web/ with its {{places}} filled. A place without a part stays."""
    return re.sub(r"\{\{(\w+)\}\}", lambda m: parts.get(m[1], m[0]), (WEB / name).read_text(encoding="utf-8"))


def packed(value):
    """Return JSON that cannot close the script element around it."""
    return json.dumps(value, ensure_ascii=False, separators=(",", ":")).replace("<", "\\u003c")


def frame():
    """Return the page without a character: its places for the title, the tree, the art and the plan are open."""
    return fill("page.html", {"style": interface() + styles("base.css", "page.css"),
                              "script": "\n".join(MODULE.sub("", (WEB / name).read_text(encoding="utf-8")) for name in PARTS)})


def page(spec):
    """Return the page of a plan as HTML."""
    tree, solved = passives.solve_plan(spec)
    plan = points(spec, tree, solved)
    who = (plan["class"], plan["ascendancyName"] or None)
    parts = {"title": html.escape(plan["title"]), "tree": packed(shapes.character(*who)), "art": packed(art(*who)), "plan": packed(plan)}
    return re.sub(r"\{\{(\w+)\}\}", lambda m: parts[m[1]], frame())


def planner():
    """Return the page that makes plans for every character without a command line."""
    return fill("planner.html", {"style": styles("base.css", "planner.css"), "library": packed(shapes.library()), "gallery": packed(gallery()),
                                 "frame": packed(frame()), "script": (WEB / "chooser.js").read_text(encoding="utf-8")})


def read_page(text):
    """Return the plan that a page holds, also after changes in the browser."""
    found = PLAN.search(text)
    if not found:
        sys.exit("这个文件里没有加点；只能读取本工具导出的网页")
    return json.loads(found[1])
