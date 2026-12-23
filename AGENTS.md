# poe2-open-skill-tree

A passive tree for players of 流放之路：降临, the Chinese server (国服) of Path of Exile 2: a command line that makes plans, and HTML pages that show and change them. `README.md` explains the project to users.

## Commands

`go build ./cmd/poe2-tree` makes the program `poe2-tree` in this folder. Without Go, download it from https://github.com/jinhuang712/poe2-open-skill-tree/releases/latest . It holds all data, so it runs in any folder.

| Need | Command |
|---|---|
| Classes and ascendancies | `poe2-tree classes` |
| Passives with an effect, and their distance from the class start | `poe2-tree find '穿刺\|impale' --class 暗影` |
| Fewest points that reach several passives | `poe2-tree route 坏死切除 手里剑 --class 暗影` |
| Points of an ascendancy, with their links and choices | `poe2-tree ascendancy 潜行者` |
| A new plan file | `poe2-tree new PLAN 暗影 潜行者 --levels 80,90` |
| Add or remove passives, also of the ascendancy | `poe2-tree add PLAN 手里剑 专家规划 --stage '80 级'`, `poe2-tree remove PLAN 手里剑` |
| A plan from a page that a reader changed | `poe2-tree import PAGE PLAN` |
| Order and totals of a full plan | `poe2-tree plan PLAN --totals` |
| A solved plan for another program, with every passive that the character sees | `poe2-tree plan PLAN --json` |
| Small passives that touch a plan, at one point each | `poe2-tree plan PLAN --beside '穿刺'` |
| What a change of a plan gains and loses | `poe2-tree compare old.json new.json` |
| One HTML file for readers, which looks like the tree of the game | `poe2-tree html PLAN PAGE` |
| The page in which anybody makes plans without a command line | `poe2-tree planner 天赋模拟器.html` |
| The same as a website, which loads the images of one character at a time | `poe2-tree site FOLDER https://example.com/tree/` |
| Passives that are lit in a screenshot of a tree | `poe2-tree read shot.webp --class 暗影 --anchor 灵巧之手=179,688 … --expect 'increased Attack Damage=151'` |
| Errors of a page, and its use like a reader or a planner | `node check_page.js PAGE 天赋模拟器.html FOLDER --shot PREFIX` |
| Tests. Those of the screenshots need `testdata/` | `go vet ./... && go test ./...` |
| Everything that a release holds, in `dist/` | `APPLE_TEAM=<team> ./release.sh`, which also signs the macOS programs and sends them to Apple |

- Passive names work in Chinese and in English. Many small passives share one name, so a plan names a small passive by the `#id` that `find --all` and `--beside` print. Patterns match both languages.
- `read` needs four or more anchors: passives that you recognise in the screenshot, each with its pixel in the original image. Take the `--expect` totals from the screenshot, without the part of the ascendancy, and look at each passive that the output calls doubtful.
- Git ignores the HTML pages in this folder, because a command writes them again in a second.

## Fields of a plan

- `class`, `title`, and `ascendancy` with `name`, `take` (its points) and `choices` (the option of a point that offers several).
- `stages`: each one has a `name`, a `budget`, and `groups` of passives to `take` in the order of play. The way to a passive follows by itself. The budget is the points available at a level: level − 1 + 24 from quests.
- `highlight` marks the core passives, `prefer` and `avoid` are patterns of English effects that break ties between routes of one length, `sockets` adds the nearest jewel sockets, and `ordered: false` hides the order of the points.

## Parts

| File | Task |
|---|---|
| `data/tree.json` | Every passive with its place, effects, links, choices, and versions for a class or an ascendancy |
| `data/chinese.json` | Chinese text of every name and effect, by the English text. A key with `#id` names one passive, where the game gives it a name of its own |
| `data/art/` | Images. `atlas.json` tells where each icon, frame and pattern is on its sheet |
| `assets.go` | Puts `data/` and `web/` into the program |
| `cmd/poe2-tree/` | The commands, and all texts for the user except errors |
| `internal/passives/` | The tree, the ascendancies, the routes and the sums |
| `internal/plan/` | Plan files: making, changing and solving them |
| `internal/page/` | The pages. `library.go` and `inner.go` hold the passives of all characters with the parts that they share |
| `internal/shot/` | Reading a screenshot |
| `release.sh`, `sign_macos.sh` | The files of a release, and the signature and notarization of the macOS programs through the account in Xcode |
| `web/` | What runs in the browser. `tree.js` holds the points, `map.js` draws, `sheets.js` writes the lists and the tip, `stages.js` and `panel.js` handle the user, and `chooser.js` with `planner.html` starts the planner |

- The files in `data/` come from a build outside this repository. Do not change them by hand, because the next build overwrites the change.
- The planner holds the page of a character as a template and fills the template like `internal/page`. After a change of `Character` in `inner.go`, change `character()` in `web/chooser.js` too. `check_page.js` compares both for every character.
- A route is the result of a search with random numbers from a fixed seed. A change of the search, of its random numbers or of the order of the passives gives existing plans another route, so leave them alone without a good reason.
- The page joins all scripts into one, so a name at the top of one file must not appear in another.
- The pages are a local, offline tool, so a page requests nothing and names no other site. Only the website of `poe2-tree site` loads images, all from its own folder, and `web/chooser.js` turns them into text before it opens a tree, so a page that a visitor saves there works offline too.
- The tree fills the window, the panels float over it, and all of them can be hidden. Without an order of the points, the bar at the bottom is gone.
- A phone must show a page well; changing a plan on a phone is not promised. A phone has little room, so the tree keeps at least 70 % of the screen in both positions, a list opens only on request, and the tip never lies on its passive. `check_page.js` measures this.
