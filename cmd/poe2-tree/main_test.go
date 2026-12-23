package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// quiet runs a command without its output.
func quiet(t *testing.T, args ...string) error {
	t.Helper()
	old := os.Stdout
	nowhere, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = nowhere
	defer func() { os.Stdout = old }()
	return run(args)
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	body, err := os.ReadFile(from)
	if err == nil {
		err = os.WriteFile(to, body, 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func TestEveryCommandOfTheSkillWorks(t *testing.T) {
	const least = 16
	text, err := os.ReadFile("../../skills/poe2-tree/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	found := regexp.MustCompile(`(?m)^poe2-tree (.*)$`).FindAllStringSubmatch(string(text), -1)
	if len(found) < least {
		t.Errorf("only %d commands", len(found))
	}
	for _, m := range found {
		line, _, _ := strings.Cut(m[1], " #")
		args := regexp.MustCompile(`'[^']*'|\S+`).FindAllString(line, -1)
		for k, word := range args {
			args[k] = strings.Trim(word, "'")
		}
		if args[0] == "compare" {
			copyFile(t, "泰坦.json", args[1])
			copyFile(t, "泰坦.json", args[2])
		}
		if err := quiet(t, args...); err != nil {
			t.Errorf("%s: %v", line, err)
		}
	}
}

func TestFlagsStandAnywhere(t *testing.T) {
	for _, line := range []string{"find --class 暗影 穿刺 --all", "find 穿刺 --all --class 暗影", "find 穿刺 --class=Shadow --within 9"} {
		if err := quiet(t, strings.Fields(line)...); err != nil {
			t.Errorf("%s: %v", line, err)
		}
	}
}

func TestWrongCommandsStopWithAReason(t *testing.T) {
	t.Chdir(t.TempDir())
	for line, reason := range map[string]string{
		"nothing":                   "没有 nothing 这个命令",
		"find 穿刺":                   "--class",
		"find ( --class 暗影":         "不是正则表达式",
		"find 穿刺 --job 暗影":          "命令写错了",
		"new my.json":               "命令写错了",
		"new my.json 暗影 --levels 0": "等级是 1 到 100",
		"new none/my.json 暗影":       "没有文件夹",
		"new my.json 暗影 泰坦":         "可以选：刺客",
		"html none.json":            "没有文件",
		"plan README.md":            "没有文件",
		"site":                      "命令写错了",
	} {
		if err := quiet(t, strings.Fields(line)...); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("%s: the error is %v, not %s", line, err, reason)
		}
	}
}
