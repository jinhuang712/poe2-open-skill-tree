# poe2-open-skill-tree

A passive tree for players of 流放之路：降临, the Chinese server (国服) of Path of Exile 2: a command line that makes plans, and HTML pages that show and change them. `README.md` explains the project to users.

A player uses the website. Only the command line runs on a computer of a player, and there an agent installs and uses it, so `README.md` gives the player one message for the agent, and `skills/poe2-tree/SKILL.md` holds all that the agent needs. Read that file to use the tool. The program carries it for `poe2-tree skill`.

## Commands

| Need | Command |
|---|---|
| The program `poe2-tree` in this folder | `go build ./cmd/poe2-tree` |
| The planner as a website, which loads the images of one character at a time | `poe2-tree site FOLDER https://example.com/tree/` |
| Errors of a page, and its use like a reader or a planner | `node check_page.js PAGE 天赋模拟器.html FOLDER --shot PREFIX` |
| Tests. Those of the screenshots need `testdata/`, and one runs every command of `SKILL.md` | `go vet ./... && go test ./...` |
| Everything that a release holds, in `dist/` | `APPLE_TEAM=<team> ./release.sh`, which also signs the macOS programs and sends them to Apple |

Git ignores the HTML pages in this folder, because a command writes them again in a second.

## Parts

| File | Task |
|---|---|
| `data/tree.json` | Every passive with its place, effects, links, choices, and versions for a class or an ascendancy |
| `data/chinese.json` | Chinese text of every name and effect, by the English text. A key with `#id` names one passive, where the game gives it a name of its own |
| `data/art/` | Images. `atlas.json` tells where each icon, frame and pattern is on its sheet |
| `skills/poe2-tree/SKILL.md` | How an agent installs and uses the program. Its links name the files of a release |
| `assets.go` | Puts `data/`, `web/` and `skills/` into the program |
| `cmd/poe2-tree/` | The commands, and all texts for the user except errors |
| `internal/passives/` | The tree, the ascendancies, the routes and the sums |
| `internal/plan/` | Plan files: making, changing and solving them |
| `internal/page/` | The pages. `library.go` and `inner.go` hold the passives of all characters with the parts that they share |
| `internal/shot/` | Reading a screenshot |
| `release.sh`, `sign_macos.sh` | The files of a release, and the signature and notarization of the macOS programs through the account in Xcode |
| `web/` | What runs in the browser. `tree.js` holds the points, `map.js` draws, `sheets.js` writes the lists and the tip, `stages.js` and `panel.js` handle the user, and `chooser.js` with `planner.html` starts the planner |

- The files in `data/` come from a build outside this repository. Do not change them by hand, because the next build overwrites the change.
- The planner holds the page of a character as a template and fills the template like `internal/page`. After a change of `Character` in `inner.go`, change `character()` in `web/chooser.js` too. `check_page.js` compares both for every character.
- A chosen attribute never changes a route, so `internal/plan` applies it after the search.
- A route is the result of a search with random numbers from a fixed seed. A change of the search, of its random numbers or of the order of the passives gives existing plans another route, so leave them alone without a good reason.
- The page joins all scripts into one, so a name at the top of one file must not appear in another.
- The pages are a local, offline tool, so a page requests nothing and names no other site. Only the website of `poe2-tree site` loads images, all from its own folder, and `web/chooser.js` turns them into text before it opens a tree, so a page that a visitor saves there works offline too.
- The tree fills the window, the panels float over it, and all of them can be hidden. Without an order of the points, the bar at the bottom is gone.
- A phone must show a page well; changing a plan on a phone is not promised. A phone has little room, so the tree keeps at least 70 % of the screen in both positions, a list opens only on request, and the tip never lies on its passive. `check_page.js` measures this.
