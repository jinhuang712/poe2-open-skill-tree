"""The passive tree, the ascendancies, and the plans that take points on them."""
import collections
import random
import re
import sys

import chinese
from files import tree_data

OTHER_START = re.compile(r"Can Allocate Passive Skills from the (\w+)'s starting point")
MORE_POINTS = re.compile(r"Grants (\d+) Passive Skill Point")


def variants(nodes, name):
    """Return the passives that have another name and effect for one class or ascendancy."""
    return {i: n["options"][name] for i, n in nodes.items() if isinstance(n.get("options"), dict) and name in n["options"]}


def join(nodes, ids):
    """Return {passive: passives next to it} for some of the passives."""
    links = collections.defaultdict(set)
    for i in ids:
        for c in nodes[i].get("connections", []):
            j = str(c["id"])
            if j in ids and j != i:
                links[i].add(j)
                links[j].add(i)
    return links


class Ascendancy:
    """The points of one ascendancy, and those that a plan takes."""
    limit = 8

    def __init__(self, name, take=(), choices=None):
        nodes = tree_data()["nodes"]
        self.name, self.choices = name, dict(choices or {})
        own = variants(nodes, name)  # Abyssal Lich is a variant of Lich
        self.nodes = {i: {**n, **own.get(i, {})} for i, n in nodes.items() if i in own or n.get("ascendancyName") == name}
        self.start = next((i for i, n in self.nodes.items() if n.get("isAscendancyStart")), None)
        if self.start is None:
            sys.exit(f"没有叫 {name} 的升华")
        self.links = join(self.nodes, set(self.nodes))
        choosers = sorted((i for i, n in self.nodes.items() if n.get("isMultipleChoice")), key=int)
        self.either = [[j for j in sorted(self.links[i], key=int) if self.nodes[j].get("isMultipleChoiceOption")] for i in choosers]
        self.taken = self.solve([p.lstrip("#") for p in take])

    def cost(self, i):
        """Return the ascendancy points that a passive costs. The options of a choice are free."""
        return int(not (i == self.start or self.nodes[i].get("isFreeAllocate") or self.nodes[i].get("isMultipleChoiceOption")))

    def points(self):
        """Return the ascendancy points that the plan spends."""
        return sum(map(self.cost, self.taken))

    def path(self, taken, goal):
        """Return the cheapest way from the taken passives to goal, in the order of play."""
        best, queue = {i: (0, []) for i in taken}, collections.deque(sorted(taken))
        while queue:
            i = queue.popleft()
            for j in sorted(self.links[i]):
                spent = best[i][0] + self.cost(j)
                if j not in best or spent < best[j][0]:
                    best[j] = (spent, [*best[i][1], j])
                    queue.append(j)
        if goal not in best:
            sys.exit(f"{self.label(goal)}（#{goal}）不能用升华点数点出来")
        return best[goal][1]

    def solve(self, goals):
        """Return every passive that the goals need, in the order of play."""
        taken = [self.start]
        for goal in goals:
            if goal not in self.nodes:
                sys.exit(f"#{goal} 不属于升华 {chinese.name(self.name)}")
            needs = (self.nodes[goal].get("unlockConstraint") or {}).get("nodes", [])
            rule = self.nodes[goal].get("variantRequirement") or {}
            if "effectId" in rule:  # this passive shows up only after a choice at another one
                self.settle(str(rule["nodeId"]), rule["effectId"], goal)
            for step in [*map(str, needs), goal]:
                taken += self.path(taken, step)
        for group in self.either:
            if len(set(group) & set(taken)) > 1:
                sys.exit(f"{'、'.join(self.label(i) for i in group if i in taken)} 只能选一个")
        return taken[1:]

    def settle(self, i, effect, goal):
        """Make the choice that another passive needs. Exit when the plan chose something else."""
        wanted = next(name for name, o in self.options(i).items() if o["effectId"] == effect)
        if self.choose(i) not in (None, wanted):
            sys.exit(f"{self.label(goal)} 需要 {self.label(i)} 选 {wanted}")
        self.choices[f"#{i}"] = wanted

    def label(self, i):
        """Return the Chinese name of a passive."""
        return chinese.name(self.nodes[i]["name"])

    def options(self, i):
        """Return the choices that a passive offers after it is taken, by their Chinese names."""
        options = self.nodes[i].get("options")
        options = options if isinstance(options, list) else []
        names = [chinese.name(o["name"]) for o in options]
        if len(set(names)) < len(names):  # these choices all have the name of the passive, so the skill that each grants tells them apart
            names = [chinese.effects(o["stats"])[-1].split(": ")[-1] for o in options]
        return dict(zip(names, options, strict=True))

    def find(self, name):
        """Find a passive by "#id" or by name, also through one of its choices. Return (id, choice)."""
        if name.lstrip("#") in self.nodes:
            return name.lstrip("#"), None
        for i, n in self.nodes.items():
            if i != self.start and name in (n["name"], self.label(i)):
                return i, None
            for choice, option in self.options(i).items():
                if name in (option["name"], choice):
                    return i, choice
        return None, None

    def namesakes(self, name):
        """Return the passives of the ascendancy that have a name."""
        return [i for i, n in self.nodes.items() if i != self.start and name in (n["name"], self.label(i))]

    def unchosen(self):
        """Return the taken passives that still need a choice."""
        return [i for i in self.taken if self.options(i) and not self.choose(i)]

    def choose(self, i):
        """Return the Chinese name of the chosen option of a passive, or None. Exit when there is no such option."""
        chosen, options = self.choices.get(f"#{i}"), self.options(i)
        found = next((name for name, o in options.items() if chosen in (o["name"], name)), None)
        if chosen and not found:
            sys.exit(f"{self.label(i)} 没有叫 {chosen} 的选项；可选：{'、'.join(options)}")
        return found

    def stats(self, i):
        """Return the English effects of a passive, with those of its chosen option."""
        chosen = self.choose(i)
        return [*(self.nodes[i].get("stats") or []), *(self.options(i)[chosen]["stats"] if chosen else [])]


class Tree:
    """The passive tree seen from the start of one class, with the changes that the ascendancy makes."""
    def __init__(self, class_name, prefer=None, ascendancy=None):
        data = tree_data()
        self.nodes = dict(data["nodes"])
        starts = {c: i for i, n in self.nodes.items() for c in n.get("classesStart") or []}
        classes = {c["name"]: c for c in data["classes"]}
        if class_name not in classes:
            sys.exit(f"没有叫 {class_name} 的职业；可用的职业：{'、'.join(map(chinese.name, classes))}")
        self.class_data, self.ascendancy = classes[class_name], ascendancy
        effects = [x for i in ascendancy.taken for x in ascendancy.stats(i)] if ascendancy else []
        self.start, others = starts[class_name], [m[1] for m in map(OTHER_START.match, effects) if m]
        self.bonus = sum(int(m[1]) for m in map(MORE_POINTS.match, effects) if m)
        # Two classes share each start, and some passives near it have another name and effect for one of the two.
        self.variants = {i: v for c in (class_name, *others) for i, v in variants(data["nodes"], c).items()}
        for i, variant in self.variants.items():
            self.nodes[i] = {**self.nodes[i], **variant}
        self.usable = {i for i, n in self.nodes.items() if i == self.start or self.open(n)}
        self.links = join(self.nodes, self.usable)
        for other in others:  # the start of the other class costs no point, so its neighbours join this start
            for i in join(self.nodes, self.usable | {starts[other]})[starts[other]]:
                self.links[self.start].add(i)
                self.links[i].add(self.start)
        self.other_starts = [starts[c] for c in others]
        self.near = {i: sorted(self.links[i]) for i in self.usable}  # sorted, so that every run gives one answer
        self.distance = self.search({self.start})[0]
        self.preferred = {i for i in self.distance if prefer and re.search(prefer, self.stats(i), re.I)}

    def open(self, node):
        """Tell whether a passive belongs to the tree of this character. Some appear only after an ascendancy point."""
        needs = node.get("unlockConstraint")
        if needs and not (self.ascendancy and {str(i) for i in needs["nodes"]} <= set(self.ascendancy.taken)):
            return False
        return bool(node.get("name")) and not (node.get("ascendancyName") or node.get("isOnlyImage") or node.get("classesStart"))

    def major(self, i):
        """Tell whether a passive is a notable or a keystone."""
        return bool(self.nodes[i].get("isNotable") or self.nodes[i].get("isKeystone"))

    def socket(self, i):
        """Tell whether a passive is a jewel socket."""
        return bool(self.nodes[i].get("isJewelSocket"))

    def label(self, i):
        """Return the name that a reader sees."""
        if self.socket(i):
            return "珠宝插槽"
        name = chinese.name(self.nodes[i]["name"])
        return name if self.major(i) else f"#{i} {name}"

    def stats(self, i):
        """Return the English effects of a passive as one line."""
        return " | ".join(self.nodes[i].get("stats") or [])

    def effects(self, i):
        """Return the Chinese effects of a passive as one line."""
        return "；".join(chinese.effects(self.nodes[i].get("stats") or []))

    def matches(self, i, pattern):
        """Tell whether the name or an effect matches a pattern, in either language."""
        return re.search(pattern, " | ".join((self.nodes[i]["name"], self.label(i), self.stats(i), self.effects(i))), re.I)

    def find(self, name):
        """Find a notable or keystone by its Chinese or English name, or any passive by "#id"; the nearest one wins."""
        if name.startswith("#"):
            return name[1:] if name[1:] in self.distance else None
        hits = [i for i in self.usable if self.major(i) and i in self.distance
                and name.strip().lower() in (self.nodes[i]["name"].strip().lower(), self.label(i).lower())]
        return min(hits, key=self.distance.get, default=None)

    def namesakes(self, name):
        """Return the small passives that have a name, nearest first."""
        hits = [i for i in self.distance if i != self.start and name in (self.nodes[i]["name"].strip(), chinese.name(self.nodes[i]["name"]))]
        return sorted(hits, key=lambda i: (self.distance[i], i))

    def lookup(self, name):
        """Find a passive like find does. Exit when there is none."""
        found = self.find(name)
        if found is None:
            sys.exit(f"没有点得到的核心天赋叫 {name}；先查名字：python3 poe2.py find '{name}' --class {chinese.name(self.class_data['name'])}")
        return found

    def search(self, sources, goals=(), inside=None):
        """Breadth-first search; stop at the first goal. Return distances, parents and that goal."""
        distance, parent, queue = {s: 0 for s in sources}, {}, collections.deque(sorted(sources))
        while queue:
            u = queue.popleft()
            for v in self.near[u]:
                if v in distance or (inside is not None and v not in inside):
                    continue
                distance[v], parent[v] = distance[u] + 1, u
                if v in goals:
                    return distance, parent, v
                queue.append(v)
        return distance, parent, None

    def attach(self, taken, goals, inside=None):
        """Join each goal to taken, nearest first. Return the new set and [(goal, points so far)]."""
        taken, goals, order = set(taken), set(goals) - set(taken), []
        while goals:
            _, parent, goal = self.search(taken, goals, inside)
            if goal is None:
                sys.exit("到不了：" + "、".join(self.label(i) for i in goals))
            u = goal
            while u not in taken:
                taken.add(u)
                u = parent[u]
            goals -= taken
            order.append((goal, len(taken) - 1))
        return taken, order

    def beside(self, taken, pattern):
        """List the small passives that match pattern and touch the route, so that each costs one point."""
        return sorted(i for i in self.usable - taken if not self.major(i) and self.links[i] & taken
                      and self.matches(i, pattern))

    def connected(self, taken):
        """Tell whether every taken point is joined to the start."""
        return len(self.search({self.start}, inside=taken)[0]) == len(taken)

    def prune(self, taken, keep):
        """Drop every point that neither carries a wanted passive nor holds the route together."""
        taken = set(taken)
        for i in sorted(taken - keep, key=lambda i: (i in self.preferred, -self.distance[i], i)):
            if self.connected(taken - {i}):
                taken.discard(i)
        return taken

    def route(self, goals, base=(), rounds=250):
        """Search for the smallest connected set holding base and goals: greedy, then local search.

        Between routes of one size, the route with more preferred points wins.
        """
        def size(taken):
            return (len(taken), -len(taken & self.preferred))
        base, goals = set(base) | {self.start}, set(goals)
        keep, rng = base | goals, random.Random(1)
        best = self.prune(self.attach(base, goals)[0], keep)
        loose = sorted(goals - base)
        for _ in range(rounds if len(loose) > 1 else 0):
            cut = set(rng.sample(loose, min(len(loose), rng.randint(1, 4))))
            partial = self.prune(set(self.search({self.start}, inside=best - cut)[0]), base)
            first = rng.sample(loose, len(loose))[: rng.randint(0, 3)]
            for goal in first:
                partial = self.attach(partial, {goal})[0]
            liked = sorted(i for i in self.preferred - best if self.links[i] & best)
            if liked and rng.random() < .5:
                partial = self.attach(partial, {rng.choice(liked)})[0]
            trial = self.prune(self.attach(partial, goals)[0], keep)
            if size(trial) <= size(best):
                best = trial
        return best

    def position(self, i):
        """Return the coordinates of a passive on the tree."""
        return self.nodes[i]["x"], self.nodes[i]["y"]


def totals(tree, taken):
    """Add up every stat line that starts with a number, so the sums stay checkable."""
    sums = collections.Counter()
    for i in taken:
        for line in tree.nodes[i].get("stats") or []:
            m = re.match(r"([+-]?\d+(?:\.\d+)?)(%? .+)$", line)
            if m:
                sums[m[2]] += float(m[1])
    return sorted(sums.items(), key=lambda item: (-item[1], item[0]))


def chinese_sums(tree, taken):
    """Add up the effects that hold one number, as {Chinese text with {} for the number: sum}."""
    sums, number = collections.Counter(), re.compile(r"\d+(?:\.\d+)?")
    for i in taken:
        for line in chinese.effects(tree.nodes[i].get("stats") or []):
            found = number.findall(line)
            if len(found) == 1:
                sums[number.sub("{}", line)] += float(found[0])
    return sums


def chinese_totals(tree, taken):
    """Return the sums of the effects as lines of Chinese text, the largest first."""
    sums = chinese_sums(tree, taken)
    return [text.format(f"{value:g}") for text, value in sorted(sums.items(), key=lambda item: (-item[1], item[0]))]


def difference(old_tree, old, tree, new):
    """Describe what a change of points adds, drops and does to the totals, as lines of text."""
    for title, owner, points in (("增加", tree, new - old), ("去掉", old_tree, old - new)):
        yield f"{title} {len(points)} 点"
        yield from sorted(f"  {owner.label(i)}: {owner.effects(i)}" for i in points)
    before, after = chinese_sums(old_tree, old), chinese_sums(tree, new)
    for text in sorted(before.keys() | after.keys()):
        if before[text] != after[text]:
            yield f"  {text.replace('{}', f'{before[text]:g} → {after[text]:g}')}"


def inner_difference(old, new):
    """Describe what changes in the ascendancy, with the choices, as lines of text."""
    def points(mine):
        return {f"{mine.label(i)}{f'，选{mine.choose(i)}' if mine.choose(i) else ''}: {'；'.join(chinese.effects(mine.stats(i)))}" for i in mine.taken} if mine else set()
    for title, lines in (("增加", points(new) - points(old)), ("去掉", points(old) - points(new))):
        yield f"{title} {len(lines)} 个天赋"
        yield from sorted(f"  {x}" for x in lines)


def solve_plan(spec):
    """Solve a plan file. Return the tree and, for each stage, (stage, points taken, [(passive, points so far)])."""
    chosen = spec.get("ascendancy")
    ascendancy = Ascendancy(chosen["name"], chosen["take"], chosen.get("choices")) if chosen else None
    tree, taken, done, solved = Tree(spec["class"], spec.get("prefer"), ascendancy), set(), None, []
    for stage in spec["stages"]:
        goals = {tree.lookup(n) for group in stage["groups"] for n in group["take"]}
        taken = tree.route(goals, taken)
        for _ in range(stage.get("sockets", 0)):
            _, _, socket = tree.search(taken, {i for i in tree.usable if tree.socket(i)} - taken)
            taken = tree.attach(taken, {socket})[0]
        done, order = done or {tree.start}, []
        for group in stage["groups"]:
            done, steps = tree.attach(done, {tree.lookup(n) for n in group["take"]}, inside=taken)
            order += steps
        assert tree.connected(taken) and done <= taken
        done = taken
        solved.append((stage, taken, order))
    return tree, solved
