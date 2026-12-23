// Command poe2-tree finds passives of Path of Exile 2, makes plans, and writes them as HTML pages.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = `poe2-tree：《流放之路：降临》（流放之路2 国服）天赋树的命令行工具

查天赋
  poe2-tree classes                          列出全部职业和升华
  poe2-tree find <词> --class <职业>         按名字或效果查找天赋，最前面的数字是离起点几点
      --all                                  连小天赋一起找
      --within <点数>                        只找离起点这么近的，默认 40
  poe2-tree route <天赋>… --class <职业>     计算点到这些天赋最少需要几点
  poe2-tree ascendancy <升华>                列出升华里的天赋和选项

做加点
  poe2-tree new <文件> <职业> [升华]         新建加点文件
      --levels 60,90                         每个等级一个阶段，默认只有 100 级
      --title <名称>
  poe2-tree add <文件> <天赋>…               加天赋，升华里的也一样；沿途的小天赋自动补齐
      --stage <阶段>                         加到哪个阶段，默认是最后一个
      --group <标题>                         在加点顺序里归到哪个标题下面
  poe2-tree remove <文件> <天赋>…            取消天赋，同时取消只为它点的小天赋
  poe2-tree attribute <文件> <力量|敏捷|智慧> [编号]…
                                             给“+5 任意属性”的小天赋选属性，不写编号就是还没选的全部；可以不选
      --points <点数>                        只选最前面的几点
                                             属性写“任意”就是取消选择
  poe2-tree import <网页> <文件>             把导出的网页还原成加点文件
  poe2-tree read <截图> --anchor <天赋=x,y>…  从截图认出点了哪些天赋，详见 poe2-tree read --help

用加点
  poe2-tree plan <文件>                      查看加点顺序
      --totals                               同时合计属性
      --beside <词>                          列出只差一点、并且符合这个词的小天赋
      --json                                 输出 JSON，方便其他程序读取
  poe2-tree compare <旧文件> <新文件>        比较两份加点
  poe2-tree html <文件> [网页]               导出成网页
  poe2-tree planner [网页]                   生成离线版的天赋模拟器
  poe2-tree site <文件夹> <网址>             把天赋模拟器生成为网站

给 AI 工具
  poe2-tree skill                            输出安装和使用说明，存成 SKILL.md 就是一个 skill

天赋可以写中文名、英文名或者编号，编号要加引号，例如 '#31288'。`

// command is one of the commands with the number of arguments that it takes.
type command struct {
	least, most int
	flags       func(*flag.FlagSet, *options)
	run         func(options, []string) error
}

// options holds the flags of all commands.
type options struct {
	class, title, levels, stage, group, beside, compare string
	all, totals, json                                   bool
	within, points                                      int
	anchors, expected                                   list
}

const many = 1 << 10

var commands = map[string]command{
	"classes": {0, 0, nil, classes},
	"find": {1, 1, func(f *flag.FlagSet, o *options) {
		classFlag(f, o)
		f.BoolVar(&o.all, "all", false, "")
		f.IntVar(&o.within, "within", farthest, "")
	}, find},
	"route":      {1, many, classFlag, route},
	"ascendancy": {1, 1, nil, ascendancy},
	"new": {2, 3, func(f *flag.FlagSet, o *options) {
		f.StringVar(&o.title, "title", "", "")
		f.StringVar(&o.levels, "levels", "100", "")
	}, create},
	"add": {2, many, func(f *flag.FlagSet, o *options) {
		f.StringVar(&o.stage, "stage", "", "")
		f.StringVar(&o.group, "group", "", "")
	}, add},
	"remove":    {2, many, nil, remove},
	"attribute": {2, many, func(f *flag.FlagSet, o *options) { f.IntVar(&o.points, "points", 0, "") }, attribute},
	"import":    {2, 2, nil, importPage},
	"read": {1, 1, func(f *flag.FlagSet, o *options) {
		classFlag(f, o)
		f.Var(&o.anchors, "anchor", "")
		f.Var(&o.expected, "expect", "")
		f.StringVar(&o.compare, "plan", "", "")
	}, readShot},
	"plan": {1, 1, func(f *flag.FlagSet, o *options) {
		f.BoolVar(&o.totals, "totals", false, "")
		f.StringVar(&o.beside, "beside", "", "")
		f.BoolVar(&o.json, "json", false, "")
	}, show},
	"compare": {2, 2, nil, compare},
	"html":    {1, 2, nil, writePage},
	"planner": {0, 1, nil, writePlanner},
	"site":    {2, 2, nil, writeSite},
	"skill":   {0, 0, nil, printSkill},
}

func classFlag(f *flag.FlagSet, o *options) { f.StringVar(&o.class, "class", "", "") }

// list is a flag that can stand several times.
type list []string

func (l *list) String() string { return "" }

// Set adds a value.
func (l *list) Set(value string) error { *l = append(*l, value); return nil }

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "错误："+err.Error())
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}
	c, ok := commands[args[0]]
	if !ok {
		return fmt.Errorf("没有 %s 这个命令\n\n%s", args[0], usage)
	}
	var o options
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	f.SetOutput(io.Discard)
	if c.flags != nil {
		c.flags(f, &o)
	}
	rest, err := parse(f, args[1:])
	if errors.Is(err, flag.ErrHelp) {
		fmt.Println(helpOf(args[0]))
		return nil
	}
	if err != nil || len(rest) < c.least || len(rest) > c.most {
		return fmt.Errorf("%s 命令写错了\n\n%s", args[0], helpOf(args[0]))
	}
	return c.run(o, rest)
}

func helpOf(name string) string {
	if name == "read" {
		return shotUsage
	}
	return usage
}

// parse reads flags that stand anywhere among the arguments.
func parse(f *flag.FlagSet, args []string) ([]string, error) {
	var rest []string
	for {
		if err := f.Parse(args); err != nil {
			return nil, err
		}
		if f.NArg() == 0 {
			return rest, nil
		}
		rest, args = append(rest, f.Arg(0)), f.Args()[1:]
	}
}
