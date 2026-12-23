"""The passives of every character as the page needs them.

The characters share most of the tree, so a library holds each part once, and character() joins the parts of one character.
web/chooser.js joins them in the same way for the page without a command line.
"""
import functools
import json
import math

import chinese
import passives
from files import tree_data

KINDS = ("small", "notable", "keystone", "socket", "start", "ascendancySmall", "ascendancyNotable", "ascendancyStart")
COLUMNS = ("names", "effects", "icons", "frames", "patterns")
NO_ASCENDANCY = {"title": "", "id": 0, "limit": 0, "start": None, "nodes": [], "lines": [], "free": [],
                 "choices": {}, "needs": {}, "when": {}, "either": [], "opens": {}, "gates": {}}


class Column:
    """Values that many passives share, so that the page holds each value once."""
    def __init__(self):
        self.values = []
        self.place = {}

    def add(self, value):
        """Return the place of a value. None stands at -1."""
        if value is None:
            return -1
        key = json.dumps(value)
        if key not in self.place:
            self.place[key] = len(self.values)
            self.values.append(value)
        return self.place[key]


def bow(tree, i, j, middle):
    """Return (x, y, radius, from, to) of the curve that joins two passives around a point."""
    (ax, ay), (bx, by), (x, y) = tree.position(i), tree.position(j), middle
    start, end = sorted((math.atan2(ay - y, ax - x), math.atan2(by - y, bx - x)))
    if end - start >= math.pi:
        start, end = end, start
    return [round(x, 1), round(y, 1), round((math.dist((ax, ay), middle) + math.dist((bx, by), middle)) / 2, 1), round(start, 4), round(end, 4)]


def kind(tree, i):
    """Return the kind of a passive of the main tree."""
    node = tree.nodes[i]
    if node.get("classesStart"):
        return "start"
    if tree.socket(i):
        return "socket"
    if node.get("isKeystone"):
        return "keystone"
    return "notable" if node.get("isNotable") else "small"


class Library:
    """The trees of all characters. middle moves an ascendancy to the middle of the tree, where the game shows it."""
    def __init__(self):
        self.columns = {name: Column() for name in COLUMNS}
        self.trees = {c["name"]: passives.Tree(c["name"]) for c in tree_data()["classes"]}
        self.first = next(iter(self.trees.values()))
        starts = {t.start for t in self.trees.values()}
        self.ids = sorted(starts | set(self.first.distance), key=int)
        self.rows = {name: {i: self.row(t, i, kind(t, i)) for i in self.ids} for name, t in self.trees.items()}
        self.common = {i for i in self.ids if all(r[i] == self.rows[self.first.class_data["name"]][i] for r in self.rows.values())}

    def row(self, tree, i, sort, node=None, middle=(0, 0)):
        """Return the columns of one passive."""
        node = node or tree.nodes[i]
        (x, y), overlay, add = tree.position(i), node.get("nodeOverlay"), {k: c.add for k, c in self.columns.items()}
        name = {"socket": "珠宝插槽", "start": ""}.get(sort)
        return [int(i), round(x - middle[0], 1), round(y - middle[1], 1), KINDS.index(sort),
                add["icons"](None if sort in ("start", "socket", "ascendancyStart") else node["icon"]),
                add["frames"]([overlay[s] for s in ("unalloc", "path", "alloc")] if overlay else None),
                add["names"](chinese.name(node["name"]) if name is None else name),
                add["effects"](chinese.effects(node.get("stats") or [])), add["patterns"](node.get("activeEffectImage"))]

    @staticmethod
    def connect(tree, nodes, ids, fresh, middle=(0, 0)):
        """Return [passive, passive, art, curve] for the connections among ids that touch a fresh one."""
        lines, done = [], set()
        for i in sorted(ids, key=int):
            for c in nodes[i].get("connections", []):
                j = str(c["id"])
                pair = frozenset((i, j))
                if j not in ids or i == j or pair in done or not pair & fresh:
                    continue
                done.add(pair)
                hidden = nodes[i].get("isHideConnection") or nodes[j].get("isHideConnection")
                art = nodes[i].get("connectionArt") or nodes[j].get("connectionArt")
                art = "" if hidden else art or ("CharacterAscendancy" if nodes[i].get("ascendancyName") else "Character")
                curve = bow(tree, i, j, c["middle"]) if "middle" in c else []
                if curve:
                    curve[0], curve[1] = round(curve[0] - middle[0], 1), round(curve[1] - middle[1], 1)
                lines.append([int(i), int(j), art, *curve])
        return lines

    def owner(self, name):
        """Return what only one class has."""
        tree = self.trees[name]
        return {"title": chinese.name(name), "id": tree.class_data["integerId"], "start": int(tree.start),
                "nodes": [row for i, row in self.rows[name].items() if i not in self.common],
                "ascendancies": [a["name"] for a in tree.class_data["ascendancies"]]}

    def inner(self, owner, place):
        """Return what an ascendancy adds to the tree of its class."""
        tree, mine = self.trees[owner], passives.Ascendancy(place["name"])
        middle, order = (place["x"], place["y"]), [a["name"] for a in self.trees[owner].class_data["ascendancies"]]
        rows, choices, needs, when = [], {}, {}, {}
        for i, node in sorted(mine.nodes.items(), key=lambda item: int(item[0])):
            sort = "ascendancyNotable" if node.get("isNotable") or node.get("isKeystone") else "ascendancySmall"
            rows.append(self.row(tree, i, "ascendancyStart" if i == mine.start else sort, node, middle))
            if mine.options(i):
                choices[i] = [{"name": name, "lines": chinese.effects(o["stats"]), "icon": self.columns["icons"].add(o.get("icon"))}
                              for name, o in mine.options(i).items()]
            if node.get("unlockConstraint"):
                needs[i] = node["unlockConstraint"]["nodes"]
            rule = node.get("variantRequirement")
            if rule:
                effects = [o["effectId"] for o in mine.options(str(rule["nodeId"])).values()]
                when[i] = [rule["nodeId"], effects.index(rule["effectId"]) if "effectId" in rule else -1]
        gates, hidden, more = self.hidden(tree, mine)
        return {"title": chinese.name(mine.name), "id": order.index(mine.name) + 1, "limit": mine.limit, "start": int(mine.start),
                "nodes": rows + hidden, "lines": self.connect(tree, mine.nodes, set(mine.nodes), set(mine.nodes), middle) + more,
                "free": [int(i) for i in mine.nodes if not mine.cost(i)], "choices": choices, "needs": needs, "when": when,
                "either": [[int(i) for i in group] for group in mine.either], "opens": self.opens(mine), "gates": gates}

    def opens(self, mine):
        """Return what the points of an ascendancy open: more points, or the start of another class.

        A point with choices has one entry for each choice. The classes whose start can be opened have no versions of
        passives of their own, so the start is all that changes.
        """
        def gift(stats):
            points = {"bonus": int(m[1]) for m in map(passives.MORE_POINTS.match, stats) if m}
            return points | {"start": int(self.trees[m[1]].start) for m in map(passives.OTHER_START.match, stats) if m}
        found = {}
        for i, node in mine.nodes.items():
            choices = [gift(o["stats"]) for o in mine.options(i).values()]
            found[i] = choices if any(choices) else [gift(node["stats"])]
        return {i: gifts for i, gifts in found.items() if any(gifts)}

    def hidden(self, tree, mine):
        """Return the passives that show up only after a point of the ascendancy: their ids by that point, their rows and their lines."""
        gates = {}
        for i, node in tree.nodes.items():
            needs = [str(k) for k in (node.get("unlockConstraint") or {}).get("nodes", [])]
            if len(needs) == 1 and needs[0] in mine.nodes and node.get("name") and not node.get("isOnlyImage"):
                gates.setdefault(needs[0], []).append(i)
        fresh = {i for ids in gates.values() for i in ids}
        rows = [self.row(tree, i, kind(tree, i)) for i in sorted(fresh, key=int)]
        return {k: [int(i) for i in ids] for k, ids in gates.items()}, rows, self.connect(tree, tree.nodes, fresh | set(self.ids), fresh)

    def glows(self):
        """Return [x, y, pattern] for the patterns behind the groups."""
        for i, n in sorted(self.first.nodes.items(), key=lambda item: int(item[0])):
            if n.get("isOnlyImage") and n.get("activeEffectImage") and not n.get("unlockConstraint"):
                x, y = self.first.position(i)
                yield [round(x), round(y), self.columns["patterns"].add(n["activeEffectImage"])]

    def data(self):
        """Return the whole library."""
        ids = set(self.ids)
        inner = {a["name"]: self.inner(name, a) for name, t in self.trees.items() for a in t.class_data["ascendancies"]}
        shared = {"kinds": KINDS, "nodes": [self.rows[self.first.class_data["name"]][i] for i in self.ids if i in self.common],
                  "lines": self.connect(self.first, self.first.nodes, ids, ids), "glows": list(self.glows())}
        return {**shared, "classes": {name: self.owner(name) for name in self.trees}, "ascendancies": inner,
                **{name: c.values for name, c in self.columns.items()}}


@functools.cache
def library():
    """Return the library of all characters. Do not change it, because every page reads this one copy."""
    return Library().data()


def character(class_name, ascendancy=None):
    """Return the tree of one character. Every part of it is independent of the points of a plan."""
    whole = library()
    own, inner = whole["classes"][class_name], whole["ascendancies"].get(ascendancy, NO_ASCENDANCY)
    return {
        **{k: whole[k] for k in ("kinds", "glows", *COLUMNS)}, "className": own["title"], "classId": own["id"], "start": own["start"],
        "nodes": whole["nodes"] + own["nodes"] + inner["nodes"], "lines": whole["lines"] + inner["lines"],
        "ascendancy": inner["title"], "ascendancyId": inner["id"], "ascendancyStart": inner["start"],
        **{k: inner[k] for k in ("limit", "free", "choices", "needs", "when", "either", "opens", "gates")},
    }
