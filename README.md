# poe2-open-skill-tree

流放之路 2 的简体中文天赋树。加点有两种方式，都导出一个 HTML 文件。对方双击文件就能打开，不需要联网。

An offline passive tree planner for Path of Exile 2, in Simplified Chinese.

![电脑上的天赋树](docs/computer.webp)

| 方式 | 适合谁 | 怎么开始 |
|---|---|---|
| 天赋模拟器 | 想自己动手点的人 | [下载网页](https://github.com/jinhuang712/poe2-open-skill-tree/releases/latest/download/poe2-skill-tree-planner.html)并双击，选职业和升华，点天赋，再点「导出网页」 |
| 命令行 | agent，以及要算路线、比较方案的人 | 见下面的用法 |

天赋模拟器包含全部职业，大小 14 MB，可以直接发给别人。`python3 poe2.py planner` 也能生成它，文件名是 `天赋模拟器.html`。

- 画面使用游戏原版的图标、边框、连线、发光图案和职业插画。
- 支持全部 10 个职业和 27 个升华，包括升华里的选项、追猎者的第二起点和神谕者的隐藏天赋。
- 鼠标停在天赋上就显示详情。修改时还会预览路线和要花的点数，退点前会标出一起退掉的天赋。
- 网页里可以拖动滑块看加点顺序，可以搜索天赋，也可以直接修改天赋并导出新的网页。
- 关掉「记录加点顺序」后，网页只显示点了哪些天赋，不显示进度条。
- 按 H 键隐藏或显示界面，只留天赋树。
- 天赋模拟器把加点保存在浏览器里，刷新后还在。换升华时会保留同一职业已点的天赋。

## 开始使用命令行

```bash
git clone https://github.com/jinhuang712/poe2-open-skill-tree.git
cd poe2-open-skill-tree
python3 poe2.py classes
```

文字和图像都在 `data/` 里，运行时不需要联网，也不需要安装其他 Python 包。

## 需要什么

| 用途 | 依赖 |
|---|---|
| 加点、导出网页 | Python 3.10 以上 |
| 从截图认出点了哪些天赋（`read_tree.py`） | [uv](https://docs.astral.sh/uv/) |
| 画攻略配图 | `rsvg-convert` |
| 检查网页 | Node、Google Chrome、全局安装的 `@playwright/cli`，以及它的 WebKit |

## 用法

```bash
python3 poe2.py find '穿刺|暴击' --class 暗影               # 按名字或效果找天赋，最前面的数字是离起点几点
python3 poe2.py route 手里剑 坏死切除 --class 暗影           # 点到这些天赋最少要几点
python3 poe2.py new my.json 暗影 潜行者 --levels 80 90      # 新建加点文件，每个等级一个阶段
python3 poe2.py add my.json 手里剑 坏死切除 --stage '80 级'   # 加天赋，路上的点自动补齐
python3 poe2.py add my.json 专家规划 伊泽洛的原型            # 升华和升华的选项也这样加
python3 poe2.py remove my.json 手里剑                      # 去掉天赋，只为它点的路一起去掉
python3 poe2.py plan my.json --totals                     # 加点顺序和属性合计
python3 poe2.py compare old.json new.json                 # 两份加点差在哪里
python3 poe2.py html my.json 我的天赋树.html                # 导出网页
python3 poe2.py planner                                   # 生成天赋模拟器
```

- 天赋名可以用中文或英文。小天赋重名很多，要用编号，并加引号，例如 `'#31288'`。用 `python3 poe2.py find '穿刺' --class 暗影 --all` 查编号。
- `python3 poe2.py import 网页.html my.json` 把导出的网页变回加点文件，网页里改过的加点也会保留。
- `python3 poe2.py --help` 列出全部命令。

## 测试

```bash
python3 -m unittest                            # 规则、加点文件和网页内容
node check_page.js 我的天赋树.html 天赋模拟器.html  # 像用户一样点一遍网页
```

`test_read_tree.py` 需要玩家的截图。仓库里没有截图，所以会跳过这部分测试。

## 限制

- 不支持武器专属天赋点，也不支持不相连的加点（例如神谕者的“非连接”效果和部分珠宝）。
- 15 个需要先点其他天赋才出现的普通天赋不在树上。
- 属性合计不含升华、装备和珠宝。
- 手机上保证能看，不保证能修改。用法见下图：点天赋看详情，点 ‹ › 一点一点地跟着加，点下方的标签打开列表。
- 天赋模拟器不能读取别人的链接或网页。要继续改别人的加点，就打开对方的网页，点「修改天赋」。
- 部分升华选项只显示技能名，不显示技能效果。
- “埋藏之刃上限”和“沙盘移动距离”这两个名字由本项目翻译，可能与游戏不同。

<img src="docs/phone.webp" width="260" alt="手机上的天赋树">

## 版权

代码使用 [MIT 许可证](LICENSE)。`data/` 里的游戏文字和图像不在其中，它们属于 Grinding Gear Games。本项目与该公司无关。
