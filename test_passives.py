"""Run with: python3 -m unittest"""
import unittest

import passives


class TreeTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tree = passives.Tree("Shadow")

    def test_names_work_in_both_languages(self):
        for chinese, english in (("手里剑", "Shuriken"), ("坏死切除", "Necrosectomy")):
            self.assertEqual(self.tree.lookup(chinese), self.tree.lookup(english))

    def test_a_class_sees_its_own_version_of_a_shared_passive(self):
        weak_points = self.tree.lookup("薄弱之处")
        self.assertEqual(weak_points, self.tree.lookup("Weak Points"))
        self.assertIn("Extracted Impale", self.tree.stats(weak_points))
        self.assertIn("Lightning", passives.Tree("Monk").stats(weak_points))

    def test_single_route_is_the_shortest_path(self):
        goal = self.tree.lookup("持久苦痛")
        self.assertEqual(len(self.tree.route({goal})) - 1, self.tree.distance[goal])

    def test_impale_core_matches_the_exact_solution(self):
        # An exact Dreyfus-Wagner solver gave 38 points for these four passives on tree 1_0.
        goals = {self.tree.lookup(n) for n in ("持久苦痛", "手里剑", "坏死切除", "折磨快感")}
        taken = self.tree.route(goals)
        self.assertEqual(len(taken) - 1, 38)
        self.assertTrue(goals <= taken and self.tree.connected(taken))

    def test_route_is_the_same_on_every_run(self):
        goals = {self.tree.lookup(n) for n in ("手里剑", "坏死切除", "魂灵结界")}
        self.assertEqual(self.tree.route(goals), passives.Tree("Shadow").route(goals))

    def test_small_passives_beside_a_route_cost_one_point(self):
        taken = self.tree.route({self.tree.lookup("持久苦痛")})
        beside = self.tree.beside(taken, "Impale")
        self.assertTrue(beside)
        for i in beside:
            self.assertEqual(self.tree.lookup(f"#{i}"), i)
            self.assertTrue(self.tree.connected(taken | {i}))

    def test_difference_names_gains_and_losses(self):
        old, new = {self.tree.start, "10364"}, {self.tree.start, "52980"}
        lines = list(passives.difference(self.tree, old, self.tree, new))
        self.assertIn("增加 1 点", lines)
        self.assertIn("  攻击伤害提高 10 → 0%", lines)
        self.assertIn("  +0 → 8 点闪避值", lines)


if __name__ == "__main__":
    unittest.main()
