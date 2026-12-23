"""Run with: uv run --with pillow python -m unittest. Without Pillow or the screenshot, these tests are skipped."""
import importlib.util
import json
import pathlib
import unittest

import passives

SHOT = pathlib.Path(__file__).parent / "testdata" / "tree-123-points.webp"
# Four rough anchors each, off by a pixel in places, as a person would read them.
ANCHORS = (
    ("灵巧之手=179,688", "坏死切除=656,370", "诡计面纱=536,788", "折磨快感=733,112"),
    ("灵巧之手=180,688", "坏死切除=656,371", "诡计面纱=535,788", "精确要点=833,1435"),
    ("持久苦痛=437,702", "精确要点=833,1434", "折磨快感=734,112", "坏死切除=655,370"),
)
AUTHOR_TOTALS = {"increased Evasion Rating": 252, "increased Attack Damage": 151, "increased maximum Energy Shield": 156,
                 "increased Hazard Damage": 60, "increased Impale Magnitude": 78}


@unittest.skipUnless(importlib.util.find_spec("PIL") and SHOT.exists(), "needs Pillow and the screenshot in testdata/")
class ReadTreeTest(unittest.TestCase):
    def test_a_reading_is_right_except_for_the_passives_that_it_calls_doubtful(self):
        import read_tree
        tree = passives.Tree("Shadow")
        truth = set(json.loads(SHOT.with_suffix(".json").read_text(encoding="utf-8")))
        for anchors in ANCHORS:
            with self.subTest(anchors=anchors):
                lit, doubtful, error = read_tree.read(tree, SHOT, read_tree.parse_anchors(tree, anchors), AUTHOR_TOTALS)
                self.assertLess(error, read_tree.WORST_ERROR)
                self.assertLessEqual(lit ^ truth, set(doubtful))
                self.assertLessEqual(len(lit ^ truth), 2)

    def test_wrong_totals_are_refused(self):
        import read_tree
        tree = passives.Tree("Shadow")
        with self.assertRaises(SystemExit):
            read_tree.read(tree, SHOT, read_tree.parse_anchors(tree, ANCHORS[0]), {"increased Attack Damage": 999})


if __name__ == "__main__":
    unittest.main()
