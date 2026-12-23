"""Plans and pages for every class and ascendancy. Run with: python3 -m unittest."""
import pathlib
import re
import tempfile
import unittest

import chinese
import passives
import plan_file
import shapes
import tree_page
from files import tree_data

ASCENDANCIES = [(c["name"], a["name"]) for c in tree_data()["classes"] for a in c["ascendancies"]]
ENGLISH = re.compile(r"[A-Za-z]{3,}")  # DPS and the like stay short
CORE = ["持久苦痛", "手里剑"]


def taken(spec):
    """Return the points of the last stage without the start."""
    tree, solved = plan_file.solve(spec)
    return solved[-1][1] - {tree.start}


def sample(class_name, ascendancy):
    """Return a plan with three notables near the start and all that fits of the ascendancy."""
    spec = plan_file.new(class_name, ascendancy)
    tree = passives.Tree(class_name)
    near = sorted((i for i in tree.distance if tree.major(i)), key=lambda i: (tree.distance[i], i))
    plan_file.add(spec, [f"#{i}" for i in near[:3]])
    mine = passives.Ascendancy(ascendancy)
    for i in mine.nodes:
        if i == mine.start or mine.nodes[i].get("variantRequirement"):
            continue
        take = [*spec["ascendancy"]["take"], f"#{i}"]
        if any(i in group and {f"#{j}" for j in group} & set(take[:-1]) for group in mine.either):
            continue
        if passives.Ascendancy(ascendancy, take).points() <= mine.limit:
            spec["ascendancy"]["take"] = take
    return spec


class EditTest(unittest.TestCase):
    def setUp(self):
        self.spec = plan_file.new("暗影", "潜行者", levels=(80, 90))
        plan_file.add(self.spec, CORE)

    def test_names_work_in_both_languages(self):
        self.assertEqual(plan_file.new("Shadow", "Infiltrator", levels=(80,)), plan_file.new("暗影", "潜行者", levels=(80,)))

    def test_a_stage_has_the_points_of_its_level(self):
        self.assertEqual([s["budget"] for s in self.spec["stages"]], [103, 113])

    def test_the_way_follows_and_leaves_with_the_passive(self):
        both = taken(self.spec)
        plan_file.remove(self.spec, ["手里剑"])
        one = taken(self.spec)
        self.assertLess(len(one), len(both))
        plan_file.add(self.spec, ["手里剑"])
        self.assertEqual(taken(self.spec), both)

    def test_a_choice_brings_its_passive(self):
        plan_file.add(self.spec, ["伊泽洛的原型", "专家规划"])
        mine = plan_file.solve(self.spec)[0].ascendancy
        self.assertEqual({"惊天劫案", "专家规划"} - {mine.label(i) for i in mine.taken}, set())
        point = mine.find("惊天劫案")[0]
        self.assertEqual(mine.choose(point), "伊泽洛的原型")
        self.assertIn("获得技能: 伊泽洛的原型", chinese.effects(mine.stats(point)))

    def test_wrong_requests_stop_with_a_reason(self):
        for names, reason in ((["没有这个"], "没有叫"), (["#1"], "没有叫")):
            with self.assertRaisesRegex(SystemExit, reason):
                plan_file.add(self.spec, names)
        on_the_way = next(i for i in taken(self.spec) if passives.Tree("Shadow").label(i).startswith("#"))
        with self.assertRaisesRegex(SystemExit, "在通往其他天赋的路上"):
            plan_file.remove(self.spec, [f"#{on_the_way}"])

    def test_a_name_that_several_passives_share_needs_a_number(self):
        spec = plan_file.new("游侠", "锐眼")
        with self.assertRaisesRegex(SystemExit, r"有 5 个天赋叫 穿刺强度.*#31288"):
            plan_file.add(spec, ["穿刺强度"])
        with self.assertRaisesRegex(SystemExit, r"(?s)投射物伤害.*升华："):  # the ascendancy has the name too
            plan_file.add(spec, ["投射物伤害"])
        self.assertEqual(spec["ascendancy"]["take"], [])

    def test_a_missing_choice_is_told(self):
        plan_file.add(self.spec, ["惊天劫案"])
        def missing():
            return "\n".join(plan_file.open_choices(plan_file.solve(self.spec)[0].ascendancy))
        self.assertIn("伊泽洛的原型", missing())
        plan_file.add(self.spec, ["伊泽洛的原型"])
        self.assertNotIn("伊泽洛的原型", missing())

    def test_a_comparison_names_the_ascendancy(self):
        before = plan_file.solve(self.spec)[0].ascendancy
        plan_file.add(self.spec, ["伊泽洛的原型"])
        lines = list(passives.inner_difference(before, plan_file.solve(self.spec)[0].ascendancy))
        self.assertTrue(any("惊天劫案，选伊泽洛的原型" in x for x in lines), lines)

    def test_wrong_files_stop_with_a_reason(self):
        with tempfile.TemporaryDirectory() as folder:
            place = pathlib.Path(folder) / "my.json"
            with self.assertRaisesRegex(SystemExit, "没有文件"):
                plan_file.load(place)
            for text, reason in (("{", "不合 JSON"), ("{}", "缺少 class、stages"), ("[]", "缺少")):
                place.write_text(text, encoding="utf-8")
                with self.assertRaisesRegex(SystemExit, reason):
                    plan_file.load(place)
            with self.assertRaisesRegex(SystemExit, "没有加点"):
                plan_file.from_page(plan_file.read_text(place))

    def test_a_page_gives_the_plan_back(self):
        plan_file.add(self.spec, ["伊泽洛的原型"])
        from_page = plan_file.from_page(tree_page.page(self.spec))
        self.assertEqual(taken(from_page), taken(self.spec))
        self.assertEqual(from_page["ascendancy"]["choices"], self.spec["ascendancy"]["choices"])
        self.assertEqual([s["budget"] for s in from_page["stages"]], [103, 113])


class SpecialAscendancyTest(unittest.TestCase):
    def test_a_second_start_costs_no_point(self):
        near_witch = passives.Tree("Sorceress")
        goal = min((i for i in near_witch.distance if near_witch.major(i)), key=lambda i: (near_witch.distance[i], i))
        spec = plan_file.new("游侠", "追猎者")
        plan_file.add(spec, ["魔巫道途"])
        plan_file.add(spec, [f"#{goal}"])
        self.assertEqual(len(taken(spec)), near_witch.distance[goal])
        self.assertGreaterEqual(plan_file.solve(spec)[0].bonus, 4)

    def test_hidden_passives_need_their_ascendancy_point(self):
        hidden = {i for i, n in tree_data()["nodes"].items() if n.get("unlockConstraint") == {"nodes": [5571]}}
        self.assertFalse(hidden & passives.Tree("Druid").distance.keys())
        seen = passives.Tree("Druid", ascendancy=passives.Ascendancy("Oracle", ["#5571"]))
        self.assertGreater(len(hidden & seen.distance.keys()), 150)

    def test_a_passive_makes_the_choice_that_it_needs(self):
        mine = passives.Ascendancy("Master at Arms", ["#2349"])
        self.assertEqual(mine.choose("635"), chinese.name("Brinerot"))
        with self.assertRaisesRegex(SystemExit, "需要"):
            passives.Ascendancy("Master at Arms", ["#2349"], {"#635": "Redblade"})

    def test_every_choice_has_its_own_name_and_a_text(self):
        for _, ascendancy in ASCENDANCIES:
            mine = passives.Ascendancy(ascendancy)
            for i, n in mine.nodes.items():
                self.assertEqual(len(mine.options(i)), len(n["options"]) if isinstance(n.get("options"), list) else 0)
                for choice, option in mine.options(i).items():
                    with self.subTest(ascendancy=ascendancy, choice=choice):
                        self.assertTrue(option["stats"])
                        self.assertEqual(passives.Ascendancy(ascendancy, [], {f"#{i}": choice}).choose(i), choice)

    def test_choices_of_one_name_survive_a_page(self):
        spec = plan_file.new("暗影", "潜行者")
        plan_file.add(spec, ["导电符文"])
        self.assertEqual(plan_file.from_page(tree_page.page(spec))["ascendancy"]["choices"], {"#15622": "导电符文"})

    def test_an_unknown_choice_stops_with_the_known_ones(self):
        with self.assertRaisesRegex(SystemExit, "可选：.*伊泽洛的原型"):
            passives.Ascendancy("Infiltrator", ["#42151"], {"#42151": "没有这个"}).choose("42151")

    def test_only_one_of_two_rivals_can_be_taken(self):
        self.assertEqual(passives.Ascendancy("Master at Arms", ["#37"]).points(), passives.Ascendancy("Master at Arms", ["#1718"]).points())
        with self.assertRaisesRegex(SystemExit, "只能选一个"):
            passives.Ascendancy("Master at Arms", ["#37", "#1718"])

    def test_abyssal_lich_is_a_version_of_lich(self):
        self.assertIn("Steward of Kulemak", [n["name"] for n in passives.Ascendancy("Abyssal Lich").nodes.values()])


class PageTest(unittest.TestCase):
    def test_every_text_is_chinese(self):
        whole = shapes.library()
        choices = [[o["name"], *o["lines"]] for inner in whole["ascendancies"].values() for list_ in inner["choices"].values() for o in list_]
        for texts in ([whole["names"]], whole["effects"], choices):
            self.assertEqual([x for list_ in texts for x in list_ if ENGLISH.search(x)], [])

    def test_every_character_has_all_its_pictures(self):
        gallery, whole = tree_page.gallery(), shapes.library()
        self.assertEqual(set(whole["patterns"]) - gallery["glow"].keys(), set())
        for class_name, ascendancy in ASCENDANCIES:
            with self.subTest(ascendancy=ascendancy):
                who = shapes.character(class_name, ascendancy)
                drawn = gallery["tree"].keys() | gallery["sheets"][ascendancy][1].keys()
                icons = {row[4] for row in who["nodes"]} | {o["icon"] for list_ in who["choices"].values() for o in list_}
                self.assertEqual({whole["icons"][k] for k in icons if k >= 0} - drawn, set())
                self.assertEqual({x for row in who["nodes"] if row[5] >= 0 for x in whole["frames"][row[5]]} - drawn, set())

    def test_a_pattern_shines_behind_the_notables(self):
        near = passives.Tree("Shadow")
        shining = [i for i in near.distance if near.nodes[i].get("isNotable") and near.nodes[i].get("activeEffectImage")]
        self.assertGreater(len(shining), 250)

    def test_a_plan_of_every_ascendancy_survives_its_page(self):
        for class_name, ascendancy in ASCENDANCIES:
            with self.subTest(ascendancy=ascendancy):
                spec = sample(class_name, ascendancy)
                tree, solved = plan_file.solve(spec)
                page = tree_page.points(spec, tree, solved)
                known = {row[0] for row in shapes.character(class_name, ascendancy)["nodes"]}
                self.assertEqual(({i for i, *_ in page["points"]} | set(page["ascendancy"])) - known, set())

    def test_an_opened_start_changes_no_passive(self):
        whole, nodes = shapes.Library(), tree_data()["nodes"]
        for owner, other in (("Ranger", "Warrior"), ("Ranger", "Sorceress")):
            near = passives.variants(nodes, other)
            self.assertEqual({i for i in near if whole.rows[owner][i] != whole.rows[other][i]}, set())

    def test_a_plan_without_an_order_stays_so(self):
        spec = plan_file.new("暗影", "潜行者")
        plan_file.add(spec, CORE)
        spec["ordered"] = False
        back = plan_file.from_page(tree_page.page(spec))
        self.assertIs(back["ordered"], False)
        self.assertEqual(taken(back), taken(spec))

    def test_pages_name_no_other_site(self):
        for page in (tree_page.page(plan_file.new("暗影", "潜行者")), tree_page.planner()):
            self.assertIsNone(re.search(r"https?://", page))


if __name__ == "__main__":
    unittest.main()
