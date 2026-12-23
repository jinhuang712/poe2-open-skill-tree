# poe2-open-skill-tree

A passive tree of Path of Exile 2 in Simplified Chinese: a command line that makes plans, and HTML pages that show and change them. `README.md` explains the project to users.

## Commands

| Need | Command |
|---|---|
| Classes and ascendancies | `python3 poe2.py classes` |
| Passives with an effect, and their distance from the class start | `python3 poe2.py find '穿刺\|impale' --class 暗影` |
| Fewest points that reach several passives | `python3 poe2.py route 坏死切除 手里剑 --class 暗影` |
| Points of an ascendancy, with their links and choices | `python3 poe2.py ascendancy 潜行者` |
| A new plan file | `python3 poe2.py new PLAN 暗影 潜行者 --levels 80 90` |
| Add or remove passives, also of the ascendancy | `python3 poe2.py add PLAN 手里剑 专家规划 --stage '80 级'`, `python3 poe2.py remove PLAN 手里剑` |
| A plan from a page that a reader changed | `python3 poe2.py import PAGE PLAN` |
| Order, totals and picture of a full plan | `python3 poe2.py plan PLAN --totals --draw PICTURE` |
| Small passives that touch a plan, at one point each | `python3 poe2.py plan PLAN --beside '穿刺'` |
| What a change of a plan gains and loses | `python3 poe2.py compare old.json new.json` |
| One HTML file for readers, which looks like the tree of the game | `python3 poe2.py html PLAN PAGE` |
| The page in which anybody makes plans without a command line | `python3 poe2.py planner 天赋模拟器.html` |
| Passives that are lit in a screenshot of a tree | `uv run read_tree.py shot.webp --anchor 灵巧之手=179,688 … --expect 'increased Attack Damage=151'` |
| Errors of a page, and its use like a reader or a planner | `node check_page.js PAGE 天赋模拟器.html --shot PREFIX` |
| Tests | `python3 -m unittest`, or `uv run --with pillow python -m unittest` with the screenshots in `testdata/` |

- Passive names work in Chinese and in English. Many small passives share one name, so a plan names a small passive by the `#id` that `find --all` and `--beside` print. Patterns match both languages.
- `read_tree.py` needs four or more anchors: passives that you recognise in the screenshot, each with its pixel in the original image. Take the `--expect` totals from the screenshot, without the part of the ascendancy, and look at each passive that the output calls doubtful.
- Git ignores the HTML pages in this folder, because a command writes them again in a second.

## Fields of a plan

- `class`, `title`, and `ascendancy` with `name`, `take` (its points) and `choices` (the option of a point that offers several).
- `stages`: each one has a `name`, a `budget`, and `groups` of passives to `take` in the order of play. The way to a passive follows by itself. The budget is the points available at a level: level − 1 + 24 from quests.
- `highlight` marks the core passives, `prefer` is a pattern that breaks ties between routes of one length, `sockets` adds the nearest jewel sockets, and `ordered: false` hides the order of the points.

## Parts

| File | Task |
|---|---|
| `data/tree.json` | Every passive with its place, effects, links, choices, and versions for a class or an ascendancy |
| `data/chinese.json` | Chinese text of every name and effect, by the English text |
| `data/art/` | Images. `atlas.json` tells where each icon, frame and pattern is on its sheet |
| `files.py`, `chinese.py` | Reading `data/` |
| `passives.py` | Tree, ascendancies, routes and plans |
| `plan_file.py` | Making and changing plan files |
| `shapes.py` | The passives of all characters for the pages, with the parts that they share |
| `drawing.py` | A picture of a plan as SVG and PNG |
| `tree_page.py`, `web/` | The pages. `tree.js` holds the points, `map.js` draws, `sheets.js` writes the lists and the tip, `stages.js` and `panel.js` handle the user, and `chooser.js` with `planner.html` starts the planner |

- The files in `data/` come from a build outside this repository. Do not change them by hand, because the next build overwrites the change.
- The planner holds the page of a character as a template and fills the template like `tree_page.py`. After a change of `character()` in `shapes.py`, change `character()` in `web/chooser.js` too. `check_page.js` compares both for every character.
- The page joins all scripts into one, so a name at the top of one file must not appear in another.
- The pages are a local, offline tool, so a page requests nothing and names no other site.
- The tree fills the window, the panels float over it, and all of them can be hidden. Without an order of the points, the bar at the bottom is gone.
- A phone must show a page well; changing a plan on a phone is not promised. A phone has little room, so the tree keeps at least 70 % of the screen in both positions, a list opens only on request, and the tip never lies on its passive. `check_page.js` measures this.
