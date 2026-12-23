"""Make a plan file, and add or remove passives in it. AGENTS.md describes the fields of a plan."""
import json
import pathlib
import re
import sys

import chinese
import passives
import tree_page
from files import tree_data

QUEST_POINTS = 24
GROUP = "核心天赋"
MOST_NAMESAKES = 6  # that a message lists


def load(path):
    """Read a plan file. Exit with a reason when it is missing or broken."""
    try:
        spec = json.loads(read_text(path))
    except json.JSONDecodeError as error:
        sys.exit(f"{path} 不是加点文件：第 {error.lineno} 行第 {error.colno} 个字符不合 JSON 的格式")
    lost = [key for key in ("class", "stages") if not isinstance(spec, dict) or key not in spec]
    if lost:
        sys.exit(f"{path} 不是加点文件：缺少 {'、'.join(lost)}。用 python3 poe2.py new 新建一个")
    return spec


def read_text(path):
    """Return the text of a file. Exit when there is none."""
    if not pathlib.Path(path).is_file():
        sys.exit(f"没有文件 {path}")
    return pathlib.Path(path).read_text(encoding="utf-8")


def save(spec, path):
    """Write a plan file, with each list of names on one line."""
    text = json.dumps(spec, ensure_ascii=False, indent=2)
    text = re.sub(r'\[\s*((?:"[^"]*",?\s*)+)\]', lambda m: "[" + re.sub(r",\s*", ", ", m[1].strip()) + "]", text)
    pathlib.Path(path).write_text(text + "\n", encoding="utf-8")


def budget(level):
    """Return the passive points of a character at a level, with those from quests."""
    return level - 1 + QUEST_POINTS


def english(name, known):
    """Return the English name of a class or an ascendancy that is given in Chinese or English."""
    found = next((k for k in known if name.lower() in (k.lower(), chinese.name(k).lower())), None)
    if found is None:
        sys.exit(f"没有叫 {name} 的；可以选：{'、'.join(map(chinese.name, known))}")
    return found


def class_name(name):
    """Return the English name of a class."""
    return english(name, [c["name"] for c in tree_data()["classes"]])


def new(class_text, ascendancy_text=None, title=None, levels=(100,)):
    """Return a plan without points, with one stage for each level."""
    data = next(c for c in tree_data()["classes"] if c["name"] == class_name(class_text))
    spec = {"title": title or chinese.name(data["name"]), "class": data["name"]}
    if ascendancy_text:
        chosen = english(ascendancy_text, [a["name"] for a in data["ascendancies"]])
        spec["title"] = title or chinese.name(chosen)
        spec["ascendancy"] = {"name": chosen, "take": [], "choices": {}}
    spec["stages"] = [{"name": f"{level} 级", "budget": budget(level), "groups": []} for level in levels]
    return spec


def solve(spec):
    """Return the tree and the solved stages. Exit when the ascendancy takes too many points."""
    tree, solved = passives.solve_plan(spec)
    if tree.ascendancy and tree.ascendancy.points() > tree.ascendancy.limit:
        sys.exit(f"升华要 {tree.ascendancy.points()} 点，只有 {tree.ascendancy.limit} 点")
    return tree, solved


def similar(tree, name):
    """Return names that hold the given text, to help after a wrong name."""
    names = {tree.label(i) for i in tree.distance if tree.major(i)}
    if tree.ascendancy:
        names |= {tree.ascendancy.label(i) for i in tree.ascendancy.nodes}
    return sorted(n for n in names if name in n)[:8]


def named(tree, i):
    """Return the text that a plan uses for a passive: its name, or "#id" when the name is not enough."""
    return tree.label(i) if tree.major(i) and tree.find(tree.label(i)) == i else f"#{i}"


def group_of(stage, name):
    """Return the passives that a group of a stage wants. Make the group when it is new."""
    found = next((g for g in stage["groups"] if g["name"] == name), None)
    if found is None:
        found = {"name": name, "take": []}
        stage["groups"].append(found)
    return found["take"]


def meant(tree, name):
    """Return the passive of the tree that a name means, or None. Exit when several passives share the name."""
    point, mine = tree.find(name), tree.ascendancy
    if point is not None or name.startswith("#"):
        return point
    outer, inner = tree.namesakes(name), mine.namesakes(name) if mine else []
    if len(outer) + len(inner) < 2:
        return outer[0] if outer else None
    rows = [f"  #{i}  离起点 {tree.distance[i]} 点：{tree.effects(i)}" for i in outer[:MOST_NAMESAKES]]
    rows += [f"  #{i}  升华：{'；'.join(chinese.effects(mine.stats(i)))}" for i in inner]
    more = f"\n  还有 {len(outer) - MOST_NAMESAKES} 个更远的" if len(outer) > MOST_NAMESAKES else ""
    sys.exit(f"有 {len(outer) + len(inner)} 个天赋叫 {name}，要写编号，例如 '#{(outer + inner)[0]}'：\n" + "\n".join(rows) + more)


def open_choices(mine):
    """Return one line for each point of the ascendancy that still needs a choice."""
    return [f"{mine.label(i)}（#{i}）还没有选效果，用 add 加上其中一个：{'、'.join(mine.options(i))}" for i in mine.unchosen()] if mine else []


def add_inner(spec, mine, name):
    """Add a point of the ascendancy by its name, its "#id" or the name of a choice. Tell whether there is one."""
    point, choice = mine.find(name) if mine else (None, None)
    if point is None:
        return False
    chosen = spec["ascendancy"]
    if f"#{point}" not in chosen["take"]:
        chosen["take"].append(f"#{point}")
    if choice:
        chosen.setdefault("choices", {})[f"#{point}"] = choice
    return True


def add(spec, names, stage=None, group=GROUP):
    """Add passives of the tree or of the ascendancy, by name or "#id". The way to them follows by itself."""
    tree = passives.solve_plan(spec)[0]
    place = next((s for s in spec["stages"] if s["name"] == stage), None) if stage else spec["stages"][-1]
    if place is None:
        sys.exit(f"没有叫 {stage} 的阶段；现有：{'、'.join(s['name'] for s in spec['stages'])}")
    for name in names:
        point = meant(tree, name)
        if point is not None:
            taken = group_of(place, group)
            taken += [named(tree, point)] if named(tree, point) not in taken else []
        elif not add_inner(spec, tree.ascendancy, name):
            near = similar(tree, name)
            sys.exit(f"没有叫 {name} 的天赋{'；相近的名字：' + '、'.join(near) if near else ''}")


def remove(spec, names):
    """Remove passives. The way that only they needed goes with them."""
    tree, solved = passives.solve_plan(spec)
    for name in names:
        point, inner = tree.find(name), tree.ascendancy.find(name)[0] if tree.ascendancy else None
        groups = [g for s in spec["stages"] for g in s["groups"] if any(tree.lookup(n) == point for n in g["take"])]
        if point is not None and groups:
            for g in groups:
                g["take"] = [n for n in g["take"] if tree.lookup(n) != point]
        elif inner and f"#{inner}" in spec["ascendancy"]["take"]:
            spec["ascendancy"]["take"].remove(f"#{inner}")
            spec["ascendancy"].get("choices", {}).pop(f"#{inner}", None)
        elif point in solved[-1][1] or (inner and inner in tree.ascendancy.taken):
            sys.exit(f"{name} 在通往其他天赋的路上，要先去掉它后面的天赋")
        else:
            sys.exit(f"{name} 没有点")
    for s in spec["stages"]:
        s["groups"] = [g for g in s["groups"] if g["take"]]


def fill(spec, tree, marked):
    """Put the points of a page into the stages of a plan. marked holds (stage, group, id, mark)."""
    for least in (1, 0):  # first only the wanted passives, and all points when the way to them differs
        for s in spec["stages"]:
            s["groups"] = []
        for stage, group, i, mark in marked:
            if mark >= least:
                group_of(spec["stages"][stage], group or GROUP).append(named(tree, i))
        if passives.solve_plan(spec)[1][-1][1] - {tree.start} == {i for _, _, i, _ in marked}:
            break
    core = [named(tree, i) for *_, i, mark in marked if mark > 1]
    if core:
        spec["highlight"] = core


def from_page(text):
    """Return the plan inside a page, also after changes in the browser."""
    page = tree_page.read_page(text)
    spec = new(page["class"], page["ascendancyName"] or None, page["title"])
    if page["ascendancyName"]:
        mine = passives.Ascendancy(page["ascendancyName"])
        choices = {f"#{i}": list(mine.options(i))[k] for i, k in page["choices"].items()}
        spec["ascendancy"] |= {"take": [f"#{i}" for i in page["ascendancy"]], "choices": choices}
    spec["stages"] = [{"name": s["name"], "budget": s["budget"], "groups": []} for s in page["stages"]]
    tree, ends = passives.solve_plan(spec)[0], [s["end"] for s in page["stages"]]
    if not page["ordered"]:
        spec["ordered"] = False
    fill(spec, tree, [(next(k for k, end in enumerate(ends) if at < end), group, str(i), mark)
                      for at, (i, group, mark) in enumerate(page["points"])])
    return spec
