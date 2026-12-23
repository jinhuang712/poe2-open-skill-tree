---
name: poe2-tree
description: 《流放之路：降临》（流放之路2 国服）天赋树的命令行工具 poe2-tree：查找天赋、计算最少点数、新建和修改加点、选属性、比较两份加点、从截图认出加点，再导出成双击就能看的网页。用户说"帮我点一套泰坦""点到这几个核心天赋要几点""哪些天赋和穿刺有关""这两份加点差在哪""把加点导出成网页"，或提到流放之路2、流放之路降临、POE2 的天赋树、加点、升华、BD 时使用。
---

# poe2-tree：流放之路2 国服天赋树

你是这个工具的使用者。玩家用平常的话提要求，你来查天赋、算路线、写加点文件，最后交给玩家一个网页。天赋的名称和效果取自国服客户端，都在程序里，断网也能用。

## 安装

先运行 `poe2-tree help`，能运行就跳过这一节。

1. 按系统下载程序，放进一个文件夹，例如 `~/.local/bin`：

   | 系统 | 文件 |
   |---|---|
   | macOS，苹果芯片 | `poe2-tree-macos-arm64` |
   | macOS，Intel 芯片 | `poe2-tree-macos-intel` |
   | Linux，x86-64 | `poe2-tree-linux` |
   | Windows，x86-64 | `poe2-tree-windows.exe`，存成 `poe2-tree.exe`，用 `curl.exe` 下载 |

   ```bash
   mkdir -p ~/.local/bin
   curl -fL -o ~/.local/bin/poe2-tree https://github.com/jinhuang712/poe2-open-skill-tree/releases/latest/download/poe2-tree-macos-arm64
   chmod +x ~/.local/bin/poe2-tree
   ```

   要用 `curl` 下载，因为 macOS 会拦截浏览器下载的程序。连不上 GitHub，而电脑上有 Go 时，改用 `GOPROXY=https://goproxy.cn,direct go install github.com/jinhuang712/poe2-open-skill-tree/cmd/poe2-tree@latest`。

2. 运行 `poe2-tree classes`，列出 10 个职业就是装好了。文件夹不在 PATH 里时，用完整路径运行，不要改玩家的 shell 配置。

3. 把这份说明存成 skill，以后的对话才知道有这个工具。程序里带着一份：

   ```bash
   mkdir -p ~/.claude/skills/poe2-tree
   poe2-tree skill > ~/.claude/skills/poe2-tree/SKILL.md
   ```

   这是 Claude Code 的位置，Codex 是 `~/.codex/skills/poe2-tree/SKILL.md`。

4. 告诉玩家程序和 skill 装在了哪里。更新时，把第 1 步和第 3 步再做一遍。

## 做一份加点

1. 弄清职业、升华、等级和主要技能。缺了哪一样就问玩家，不要猜。
2. 用 `find` 和 `ascendancy` 读天赋的原文，再决定点什么。名字相近的效果可能完全不同。
3. 用 `route` 比较几种选法各要多少点，再用 `new` 和 `add` 写成加点文件。沿途的小天赋会自动补齐。
4. 用 `plan --totals` 核对点数和合计。点数有剩时，用 `plan --beside` 找旁边只差一点的小天赋。
5. 用 `html` 导出网页，把文件的位置告诉玩家，并说明每个核心天赋为什么要点。玩家可以在网页上点“修改天赋”自己调整，改完导出的网页能用 `import` 读回来。

玩家只想自己动手点时，请他打开 https://huangjin.online/poe2/skill-tree/ ，不需要安装。

## 命令

```bash
poe2-tree classes                               # 列出全部职业和升华
poe2-tree find '晕眩|重锤' --class 战士          # 按名字或效果查找核心天赋，最前面的数字是离起点几点
poe2-tree find 护甲 --class 战士 --all --within 8  # 连小天赋一起找，只找 8 点以内的
poe2-tree route 碾碎 回荡冲击 --class 战士        # 点到这些天赋最少需要几点
poe2-tree ascendancy 泰坦                       # 升华里的天赋和选项
poe2-tree new 泰坦.json 战士 泰坦 --levels 60,90  # 新建加点文件，每个等级一个阶段
poe2-tree add 泰坦.json 碾碎 --stage '60 级'      # 加到一个阶段，默认是最后一个；升华里的天赋也用 add
poe2-tree add 泰坦.json 回荡冲击 --group 重锤      # 加到一个标题下面
poe2-tree remove 泰坦.json 回荡冲击               # 取消天赋，同时取消只为它点的小天赋
poe2-tree attribute 泰坦.json 力量 --points 2     # 给最前面 2 个属性小天赋选力量
poe2-tree attribute 泰坦.json 任意               # 全部改回任意属性
poe2-tree plan 泰坦.json --totals               # 加点顺序和属性合计
poe2-tree plan 泰坦.json --beside '护甲|生命'     # 只差一点、并且符合这个词的小天赋
poe2-tree plan 泰坦.json --json                 # 输出 JSON，带有每个天赋的编号，方便其他程序读取
poe2-tree compare 旧.json 新.json               # 两份加点增减了什么
poe2-tree html 泰坦.json 泰坦.html               # 导出成网页
poe2-tree import 泰坦.html 加点.json             # 把导出的网页还原成加点文件
poe2-tree planner 天赋模拟器.html                # 生成离线版的天赋模拟器
```

- 天赋可以写中文名或英文名。小天赋经常重名，要写编号，例如 `'#31288'`，编号由 `find --all` 和 `plan --beside` 给出。查找的词是正则表达式，中文和英文的效果都能匹配。
- `route` 和 `plan` 每行前面的数字是累计点数。各阶段的点数也是累计的，90 级的 113 点包含 60 级已经点的部分。
- `plan` 只列出加点文件里写了的天赋。路上顺带点到的核心天赋在 `plan --json` 里，它们的 `major` 是 `true`，也在阶段的 `points` 里。
- 升华最多 8 点，不分阶段，所以 `--stage` 对升华里的天赋没有作用。需要分先后时，直接告诉玩家。
- “+5 任意属性”的小天赋可以选力量、敏捷或智慧，也可以一直不选。`attribute` 不写编号时处理全部还没选的，写了编号就只处理这些。选属性不会改变路线。
- `read` 从截图认出点了哪些天赋，用法见 `poe2-tree read --help`。它需要至少 4 个你认得出的天赋和它们在原图上的坐标。用截图里的合计作 `--expect`，不含升华的部分，并逐个核对输出里标为可疑的天赋。

## 加点文件

可以直接修改加点文件，改完用 `plan` 检查。

| 字段 | 内容 |
|---|---|
| `class`、`title` | 职业和名称 |
| `ascendancy` | 升华：`name`，点了的天赋 `take`，多选一的天赋选了什么 `choices` |
| `stages` | 每个阶段的 `name`、可用点数 `budget`，以及分组 `groups`。组里的 `take` 按加点顺序排列，只写想要的天赋，路线会自动算出 |
| `attributes` | 选了属性的小天赋编号，例如 `{"智慧": ["#722"]}`，没列出的就是任意属性 |
| `highlight` | 标为核心的天赋 |
| `prefer`、`avoid` | 几条路线一样长时，优先或避开哪些效果，写英文效果的正则表达式 |
| `sockets` | 在一个阶段里再点几个最近的珠宝插槽 |
| `ordered` | 写 `false` 就不显示加点顺序 |

一个等级的可用点数是等级减 1，再加任务给的 24 点。90 级是 113 点。

## 算不出来的东西

- 合计只包含天赋树，不包含升华、装备和珠宝。工具不计算伤害，不要把推测说成算出来的结果。
- 不支持武器专属天赋点，也不支持不相连的加点。
