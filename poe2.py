#!/usr/bin/env python3
"""Passive trees of Path of Exile 2: plans for every class and ascendancy, and pages that show them.

  read the tree
    poe2.py classes                                     every class with its ascendancies
    poe2.py find '穿刺|impale' --class 暗影              passives by effect or name, with distance
    poe2.py ascendancy 潜行者                            points of an ascendancy, with their links
    poe2.py route 坏死切除 手里剑 --class 暗影            fewest points that reach the given passives
  make a plan
    poe2.py new my.json 暗影 潜行者 --levels 80 90       a plan file without points
    poe2.py add my.json 手里剑 专家规划                   add passives, also of the ascendancy; the way follows by itself
    poe2.py remove my.json 手里剑                        remove them again
    poe2.py import tree.html my.json                    a plan from an HTML page of this tool, also after changes in the browser
  use a plan
    poe2.py plan my.json --totals                       order and totals
    poe2.py html my.json tree.html                      one HTML file that looks like the tree of the game
    poe2.py planner                                     one HTML file in which anybody makes plans without this tool
    poe2.py compare old.json new.json                   what a change of a plan gains and loses
"""
import argparse
import pathlib
import re
import sys

import chinese
import passives
import plan_file
import tree_page
from drawing import draw
from files import tree_data

MOST_LEVEL = 100


# ---- commands

def cmd_classes(_):
    """Print every class with its ascendancies."""
    for c in tree_data()["classes"]:
        print(f"{chinese.name(c['name'])}（{c['name']}）：" + "、".join(f"{chinese.name(x['name'])}（{x['name']}）" for x in c["ascendancies"]))


def cmd_find(a):
    """Print the passives that match a pattern, nearest first."""
    tree = passives.Tree(plan_file.class_name(a.cls))
    hits = [i for i in tree.distance if (a.all or tree.major(i)) and tree.matches(i, a.pattern)]
    for i in sorted(hits, key=lambda i: (tree.distance[i], i)):
        if tree.distance[i] <= a.within:
            print(f"{tree.distance[i]:3}  {tree.label(i)} ({tree.nodes[i]['name'].strip()}): {tree.effects(i)}")


def cmd_route(a):
    """Print the smallest route to the given passives."""
    tree = passives.Tree(plan_file.class_name(a.cls))
    goals = {tree.lookup(n) for n in a.passives}
    taken = tree.route(goals)
    print(f"{len(taken) - 1} 点")
    for goal, points in tree.attach({tree.start}, goals, inside=taken)[1]:
        print(f"{points:4}  {tree.label(goal)}: {tree.effects(goal)}")


def cmd_plan(a):
    """Print, and optionally draw, a staged plan."""
    spec = plan_file.load(a.spec)
    tree, solved = plan_file.solve(spec)
    for stage, taken, order in solved:
        print(f"## {stage['name']}：{used(tree, stage, taken)}")
        for goal, points in order:
            print(f"{points:4}  {tree.label(goal)}: {tree.effects(goal)}")
        for i in tree.beside(taken, a.beside) if a.beside else ():
            print(f"  +1  {tree.label(i)}: {tree.effects(i)}")
        if a.totals:
            print(*(f"      {line}" for line in passives.chinese_totals(tree, taken)), sep="\n")
    mine = tree.ascendancy
    if mine:
        print(f"## 升华 {chinese.name(mine.name)}：{mine.points()}/{mine.limit} 点")
        for i in mine.taken:
            choice = f"，选{mine.choose(i)}" if mine.choose(i) else ""
            print(f"      #{i} {mine.label(i)}{choice}: {'；'.join(chinese.effects(mine.stats(i)))}")
        print(*(f"      ⚠️ {x}" for x in plan_file.open_choices(mine)), sep="\n", end="\n" if mine.unchosen() else "")
    if a.draw:
        draw(tree, [s[1] for s in solved], {tree.lookup(n) for n in spec.get("highlight", [])}, a.draw)


def used(tree, stage, taken):
    """Return how many points a stage uses, as text."""
    points, most = len(taken) - 1, stage["budget"] + tree.bonus
    return f"{points}/{most} 点" + (f"，超出 {points - most} 点" if points > most else "")


def change(path, edit, a):
    """Change a plan file, and print the points before and after."""
    spec = plan_file.load(path)
    before = plan_file.solve(spec)[1]
    edit(spec, a)
    tree, after = plan_file.solve(spec)
    plan_file.save(spec, path)
    for (stage, taken, _), (_, old, _) in zip(after, before, strict=False):
        print(f"{stage['name']}：{used(tree, stage, taken)}（原来 {len(old) - 1} 点）")
    if tree.ascendancy:
        print(f"升华：{tree.ascendancy.points()}/{tree.ascendancy.limit} 点", *plan_file.open_choices(tree.ascendancy), sep="\n")


def output(path):
    """Return the path of a file to write. Exit when its folder does not exist."""
    out = pathlib.Path(path)
    if not out.parent.is_dir():
        sys.exit(f"没有文件夹 {out.parent}")
    return out


def write_new(spec, path):
    """Write a plan to a file that does not exist yet, and tell what it holds."""
    if output(path).exists():
        sys.exit(f"{path} 已经存在")
    tree, solved = plan_file.solve(spec)
    plan_file.save(spec, path)
    print(f"{path}：{spec['title']}，" + "，".join(f"{stage['name']} {used(tree, stage, taken)}" for stage, taken, _ in solved),
          *plan_file.open_choices(tree.ascendancy), sep="\n")


def cmd_new(a):
    """Write a plan file without points."""
    write_new(plan_file.new(a.cls, a.ascendancy, a.title, a.levels), a.file)


def cmd_add(a):
    """Add passives to a plan file."""
    change(a.file, lambda spec, a: plan_file.add(spec, a.passives, a.stage, a.group), a)


def cmd_remove(a):
    """Remove passives from a plan file."""
    change(a.file, lambda spec, a: plan_file.remove(spec, a.passives), a)


def cmd_import(a):
    """Write the plan inside an HTML page."""
    write_new(plan_file.from_page(plan_file.read_text(a.page)), a.file)


def cmd_html(a):
    """Write a plan as one HTML file."""
    out = output(a.out or pathlib.Path(a.file).with_suffix(".html"))
    spec = plan_file.load(a.file)
    plan_file.solve(spec)
    out.write_text(tree_page.page(spec), encoding="utf-8")
    print(f"{out}：{out.stat().st_size / 1e6:.1f} MB")


def cmd_planner(a):
    """Write the page that makes plans without a command line."""
    out = output(a.out)
    out.write_text(tree_page.planner(), encoding="utf-8")
    print(f"{out}：{out.stat().st_size / 1e6:.1f} MB")


def cmd_compare(a):
    """Print, stage by stage, what changes between two plans."""
    (old_tree, old), (tree, new) = (passives.solve_plan(plan_file.load(p)) for p in (a.old, a.new))
    for (stage, before, _), (_, after, _) in zip(old, new, strict=False):
        print(f"## {stage['name']}：{len(before) - 1} → {len(after) - 1} 点", *passives.difference(old_tree, before, tree, after), sep="\n")
    if len(old) != len(new):
        print(f"阶段的数量不同：{len(old)} → {len(new)}，只比较了前 {min(len(old), len(new))} 个")
    if old_tree.ascendancy or tree.ascendancy:
        print("## 升华", *passives.inner_difference(old_tree.ascendancy, tree.ascendancy), sep="\n")


def cmd_ascendancy(a):
    """Print the points of an ascendancy, with the choices that some of them offer."""
    names = [x["name"] for c in tree_data()["classes"] for x in c["ascendancies"]]
    mine = passives.Ascendancy(plan_file.english(a.name, names))
    for i, n in mine.nodes.items():
        near = "、".join(f"#{j}" for j in sorted(mine.links[i], key=int))
        print(f"#{i} {mine.label(i)}（{mine.cost(i)} 点）: {'；'.join(chinese.effects(n.get('stats') or []))}  [连着 {near}]")
        for name, o in mine.options(i).items():
            print(f"      可选 {name}: {'；'.join(chinese.effects(o['stats']))}")


def pattern(text):
    """Return a regular expression from the command line, after a check."""
    try:
        re.compile(text)
    except re.error as error:
        raise argparse.ArgumentTypeError(f"{text} 不是正则表达式（{error}）；括号等符号前面加 \\") from None
    return text


def level(text):
    """Return a level from the command line, after a check."""
    if not text.isdigit() or not 1 <= int(text) <= MOST_LEVEL:
        raise argparse.ArgumentTypeError(f"等级是 1 到 {MOST_LEVEL} 的数字，不是 {text}")
    return int(text)


def main():
    """Read the command line and run one command."""
    if sys.version_info < (3, 10):
        sys.exit(f"需要 Python 3.10 以上，现在是 {sys.version.split()[0]}")
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = parser.add_subparsers(required=True)

    def command(name, run, *arguments):
        p = sub.add_parser(name)
        p.set_defaults(run=run)
        for flags, options in arguments:
            p.add_argument(*flags, **options)

    cls = (["--class"], dict(dest="cls", required=True, help="class, in Chinese or English"))
    file = (["file"], dict(help="plan file"))
    many = (["passives"], dict(nargs="+", help="name, or '#id' in quotes"))
    command("classes", cmd_classes)
    command("find", cmd_find, (["pattern"], dict(type=pattern, help="text of a name or an effect")), cls,
            (["--within"], dict(type=int, default=40, help="at most so many points from the start")),
            (["--all"], dict(action="store_true", help="small passives too")))
    command("route", cmd_route, many, cls)
    command("ascendancy", cmd_ascendancy, (["name"], dict(help="in Chinese or English")))
    command("new", cmd_new, file, (["cls"], dict(help="class")), (["ascendancy"], dict(nargs="?", help="none without this")), (["--title"], dict(help="name of the build")),
            (["--levels"], dict(nargs="+", type=level, default=[MOST_LEVEL], help="one stage for each level; 100 without this")))
    command("add", cmd_add, file, many, (["--stage"], dict(help="name of the stage that gets the passives; the last one without this")),
            (["--group"], dict(default=plan_file.GROUP, help="heading in the order of play")))
    command("remove", cmd_remove, file, many)
    command("import", cmd_import, (["page"], dict(help="HTML page of this tool")), file)
    command("html", cmd_html, file, (["out"], dict(nargs="?", help="HTML file; the name of the plan file without this")))
    command("planner", cmd_planner, (["out"], dict(nargs="?", default="天赋模拟器.html", help="HTML file; 天赋模拟器.html without this")))
    command("plan", cmd_plan, (["spec"], dict(help="plan file")), (["--draw"], dict(help="write a picture, as SVG and PNG")),
            (["--totals"], dict(action="store_true", help="also print the sums of the effects")),
            (["--beside"], dict(type=pattern, help="also list matching small passives that cost one more point")))
    command("compare", cmd_compare, (["old"], dict(help="plan file")), (["new"], dict(help="plan file")))
    args = parser.parse_args()
    args.run(args)


if __name__ == "__main__":
    main()
