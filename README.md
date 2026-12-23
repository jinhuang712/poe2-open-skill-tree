<a href="https://huangjin.online/poe2/skill-tree/"><img src="docs/hero.webp" alt="流放之路：降临 国服天赋模拟器。天赋怎么点，一页说清"></a>

<p align="center">
  <a href="https://huangjin.online/poe2/skill-tree/"><img src="docs/online.png" width="160" alt="在线使用"></a>
  &nbsp;
  <a href="https://github.com/jinhuang712/poe2-open-skill-tree/releases/latest/download/poe2-skill-tree-planner.html"><img src="docs/download.png" width="160" alt="下载离线版"></a>
</p>

这是一个为《流放之路：降临》（流放之路2 国服）制作的天赋模拟器。天赋的名称和效果取自国服客户端，数值也逐项核对过，图标、连线和职业插画使用游戏原版。因此，模拟器里的天赋树和你在游戏里看到的是同一棵。

点好的天赋可以导出成一个网页文件，发给朋友或者附在攻略里。对方双击打开，就能看到点了哪些天赋，以及先点哪个、后点哪个。

在线版不需要注册，打开就能用。离线版是一个 14 MB 的网页文件，下载之后断网也能使用。

![选择战士和泰坦，点亮几个核心天赋，再回放一套完整的加点](docs/demo.webp)

## 主要功能

<table>
  <tr>
    <td width="33%"><img src="docs/way.webp" alt="鼠标停在核心天赋“震荡波”上，路线已经标出，提示需要 5 点"></td>
    <td width="33%"><img src="docs/order.webp" alt="滑块停在第 58 点，后面还有 60 级和 90 级两个阶段"></td>
    <td width="33%"><img src="docs/send.webp" alt="同一份加点在电脑和手机上的样子"></td>
  </tr>
  <tr>
    <td valign="top"><b>自动补齐路线</b><br>点一下想要的核心天赋，沿途的小天赋会自动点上。点之前把鼠标移上去，可以先看到路线和需要的点数。</td>
    <td valign="top"><b>回放加点顺序</b><br>拖动底部的滑块，可以从第一点看到最后一点。加点还可以分成几个阶段，例如 60 级点到哪里、90 级点到哪里。</td>
    <td valign="top"><b>导出网页</b><br>导出的网页在电脑和手机上都能打开。朋友如果想调整，点“修改天赋”就可以在你的基础上继续点。</td>
  </tr>
</table>

除此之外，还有这些功能：

- 收录全部 10 个职业和 27 个升华。
- 可以按名字或效果搜索天赋。例如搜索“穿刺”，相关的天赋都会在树上标出来。
- “属性合计”会汇总已点天赋的全部加成，方便比较不同的方案。
- 加点自动保存在浏览器里，关闭网页之后再打开，仍然可以接着点。
- 按 H 键可以隐藏界面，只留下天赋树，适合截图。

## 让 AI 帮你点

这个项目还提供了一个命令行工具 `poe2-tree`，用法写在 `AGENTS.md` 里，因此 Claude Code、Codex 这类 AI 工具可以直接操作天赋树。先把项目下载到本地：

```bash
git clone https://github.com/jinhuang712/poe2-open-skill-tree.git
cd poe2-open-skill-tree
```

然后在这个文件夹里启动 AI 工具，用平常说话的方式提出要求，例如：

- 帮我点一套重锤泰坦，60 级先成型，90 级再补防御。
- 暗影的起点附近，有哪些核心天赋和穿刺有关？
- 比较一下这两份加点，差别在哪里？

AI 会自己查找天赋、计算路线，最后生成一个同样的网页。

## 命令行用法

`poe2-tree` 只有一个文件，天赋数据和图片都包含在里面，所以不用安装其他依赖，断网也能使用。你可以在[发布页](https://github.com/jinhuang712/poe2-open-skill-tree/releases/latest)下载 macOS、Windows 或 Linux 的版本。如果电脑上装有 Go，也可以用一条命令安装：

```bash
go install github.com/jinhuang712/poe2-open-skill-tree/cmd/poe2-tree@latest
```

下面的例子会新建一份泰坦的加点，点上两个核心天赋，再导出成网页：

```bash
poe2-tree new 泰坦.json 战士 泰坦 --levels 90
poe2-tree add 泰坦.json 碾碎 回荡冲击
poe2-tree html 泰坦.json 泰坦.html
```

<details>
<summary>其他常用命令</summary>

```bash
poe2-tree classes                              # 列出全部职业和升华
poe2-tree find '晕眩' --class 战士              # 查找天赋，并显示离起点有几点
poe2-tree route 碾碎 回荡冲击 --class 战士       # 计算点到这些天赋最少需要几点
poe2-tree ascendancy 泰坦                      # 查看升华里的天赋
poe2-tree remove 泰坦.json 碾碎                 # 取消一个天赋，同时取消只为它点的小天赋
poe2-tree plan 泰坦.json --totals              # 查看加点顺序和属性合计
poe2-tree compare 旧.json 新.json              # 比较两份加点
poe2-tree import 泰坦.html 加点.json           # 把导出的网页还原成加点文件
poe2-tree planner                             # 重新生成离线版的天赋模拟器
```

小天赋经常重名，所以需要用编号指定，例如 `'#31288'`。编号可以用 `find` 加上 `--all` 查到。运行 `poe2-tree help` 可以看到全部命令。

在 macOS 上，可以用下面的命令下载。英特尔芯片的机型需要把 `arm64` 换成 `intel`：

```bash
curl -L -o poe2-tree https://github.com/jinhuang712/poe2-open-skill-tree/releases/latest/download/poe2-tree-macos-arm64
chmod +x poe2-tree
```

如果是用浏览器下载的，macOS 可能会拦截它，对下载的文件执行一次 `xattr -c` 就能解除。

</details>

## 目前的限制

- 手机适合查看加点，修改加点建议使用电脑。
- 暂不支持武器专属天赋点，也不支持不相连的加点，例如部分珠宝的效果。
- “属性合计”只计算天赋树本身，不包含升华、装备和珠宝。
- 有 15 个天赋需要先点其他天赋才会出现，目前没有收录。
- 部分升华选项只显示技能名，不显示技能的效果。
- 国服客户端里有两个天赋还没有译名，这里暂时叫作“埋藏之刃上限”和“沙盘移动距离”。

## 版权说明

这是玩家自制的项目，与 Grinding Gear Games 没有关联。游戏中的文字和图像归 Grinding Gear Games 所有，代码使用 [MIT 许可证](LICENSE)。
