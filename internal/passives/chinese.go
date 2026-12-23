package passives

import (
	"encoding/json/v2"
	"strconv"
	"strings"
	"sync"

	assets "github.com/jinhuang712/poe2-open-skill-tree"
)

const mostLines = 7 // that one effect takes in the tree

type texts struct {
	Names   map[string]string `json:"names"`   // by the English name, or by name#number where the game gives one passive a name of its own
	Effects map[string]string `json:"effects"` // by the English lines
}

var chinese = sync.OnceValue(func() texts {
	var t texts
	must(json.Unmarshal(assets.Read("data/chinese.json"), &t))
	return t
})

// Chinese returns the Chinese name of a class or an ascendancy, or the English name when none is known.
func Chinese(english string) string {
	english = strings.TrimSpace(english)
	if name := chinese().Names[english]; name != "" {
		return name
	}
	return english
}

// chineseOf returns the Chinese name of a passive.
func chineseOf(n Node) string {
	if name := chinese().Names[strings.TrimSpace(n.Name)+"#"+strconv.Itoa(n.Number)]; name != "" {
		return name
	}
	return Chinese(n.Name)
}

// Effects returns the Chinese text of effects. The tree breaks a long effect into lines, so the longest known piece wins.
// A line without a translation stays English.
func Effects(english []string) []string {
	out := []string{}
	for at := 0; at < len(english); {
		size, text := piece(english[at:])
		out = append(out, text)
		at += size
	}
	return out
}

func piece(lines []string) (int, string) {
	for n := min(mostLines, len(lines)); n > 0; n-- {
		if text := chinese().Effects[strings.Join(lines[:n], "\n")]; text != "" {
			return n, text
		}
	}
	return 1, lines[0]
}

// Line returns the Chinese text of effects in one line.
func Line(english []string) string { return strings.Join(Effects(english), "；") }
