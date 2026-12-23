package page

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"html"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"
	"sync"

	assets "github.com/jinhuang712/poe2-open-skill-tree"
	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
	"github.com/jinhuang712/poe2-open-skill-tree/internal/plan"
)

var (
	scripts = []string{"tree.js", "map.js", "sheets.js", "dom.js", "stages.js", "panel.js"}
	imports = regexp.MustCompile(`(?m)^import .*\n`)
	exports = regexp.MustCompile(`(?m)^export (\w)`)
	hole    = regexp.MustCompile(`\{\{(\w+)\}\}`)
)

// give turns the name of an image into what the page holds for it.
type give func(name string) string

func art(name string) []byte { return assets.Read("data/art/" + name + ".webp") }

func embedded(name string) string {
	return "data:image/webp;base64," + base64.StdEncoding.EncodeToString(art(name))
}

var atlas = sync.OnceValue(func() map[string]jsontext.Value {
	var out map[string]jsontext.Value
	if err := json.Unmarshal(assets.Read("data/art/atlas.json"), &out); err != nil {
		panic(err) // the file is part of the program
	}
	return out
})

func images(g give) Entries {
	var out Entries
	for _, name := range []string{"tree", "glow", "ring", "marker"} {
		out = append(out, Entry{name, g(name)})
	}
	return out
}

func sharedArt() Entries {
	return Entries{{"lines", atlas()["lines"]}, {"tree", atlas()["tree"]}, {"glow", atlas()["glow"]}}
}

// gallery returns the art of all characters.
func gallery(g give) Entries {
	var classes, inner, sheets Entries
	for _, c := range passives.Classes() {
		classes = append(classes, Entry{c.Name, g("portrait-" + c.Name)})
		for _, a := range c.Ascendancies {
			inner = append(inner, Entry{a.Name, g("portrait-" + a.Name)})
			sheets = append(sheets, Entry{a.Name, []any{g(a.Name), atlas()[a.Name]}})
		}
	}
	return append(Entries{{"images", images(g)}, {"portraits", append(classes, inner...)}, {"sheets", sheets}}, sharedArt()...)
}

// artOf returns the images that one character needs, and the places on them.
func artOf(class, ascendancy string) Entries {
	own, places := images(embedded), jsontext.Value("{}")
	if ascendancy == "" {
		own = append(own, Entry{"portrait", embedded("portrait-" + class)})
	} else {
		own = append(own, Entry{"portrait", embedded("portrait-" + ascendancy)}, Entry{"ascendancy", embedded(ascendancy)})
		places = atlas()[ascendancy]
	}
	return append(Entries{{"images", own}, {"ascendancy", places}}, sharedArt()...)
}

func web(name string) string { return string(assets.Read("web/" + name)) }

// variables returns the art of the panels for the stylesheet.
func variables() string {
	files, err := fs.Glob(assets.Files, "data/art/ui-*.webp")
	if err != nil {
		panic(err) // the pattern is right
	}
	var out strings.Builder
	out.WriteString(":root {\n")
	for _, file := range files {
		name := strings.TrimSuffix(path.Base(file), ".webp")
		out.WriteString("  --" + name + ": url(" + embedded(name) + ");\n")
	}
	return out.String() + "}\n"
}

func icon() string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(assets.Read("web/icon.png"))
}

// fill puts parts into the {{places}} of a text. A place without a part stays.
func fill(text string, parts map[string]string) string {
	return hole.ReplaceAllStringFunc(text, func(place string) string {
		if part, ok := parts[place[2:len(place)-2]]; ok {
			return part
		}
		return place
	})
}

// packed returns JSON that cannot close the script element around it.
func packed(value any) string { return strings.ReplaceAll(string(encoded(value)), "<", `\u003c`) }

// frame returns the page without a character: its places for the title, the tree, the art and the plan are open.
var frame = sync.OnceValue(func() string {
	var script []string
	for _, name := range scripts { // the page holds all parts in one script
		script = append(script, exports.ReplaceAllString(imports.ReplaceAllString(web(name), ""), "$1"))
	}
	return fill(web("page.html"), map[string]string{
		"icon": icon(), "style": variables() + web("base.css") + web("page.css"), "script": strings.Join(script, "\n"),
	})
})

// Of returns the page of a plan.
func Of(s *plan.Solved) (string, error) {
	draft, err := s.Draft()
	if err != nil {
		return "", err
	}
	return fill(frame(), map[string]string{
		"title": html.EscapeString(draft.Title), "plan": packed(draft),
		"tree": packed(Character(draft.Class, draft.Ascendancy)), "art": packed(artOf(draft.Class, draft.Ascendancy)),
	}), nil
}

// Planner returns the page that makes plans for every character without a command line.
func Planner() string { return planner(embedded, "", "，不需要联网") }

func planner(g give, head, offline string) string {
	return fill(web("planner.html"), map[string]string{
		"icon": icon(), "head": head, "offline": offline, "style": web("base.css") + web("planner.css"),
		"library": packed(Library()), "gallery": packed(gallery(g)), "frame": packed(frame()), "script": web("chooser.js"),
	})
}

// Site returns the planner as a website at an address: the content by the place in its folder. It loads the images of a character
// when the user chooses it.
func Site(address string) map[string][]byte {
	const digits = 8
	out := map[string][]byte{"share.jpg": assets.Read("web/site/share.jpg")}
	link := func(name string) string {
		body := art(name)
		sum := sha256.Sum256(body)
		out["art/"+name+".webp"] = body
		return "art/" + url.PathEscape(name) + ".webp?" + hex.EncodeToString(sum[:])[:digits] // a new image gets a new address, past the cache of the browser
	}
	head := fill(web("site/head.html"), map[string]string{"url": html.EscapeString(strings.TrimRight(address, "/") + "/")})
	out["index.html"] = []byte(planner(link, head, ""))
	return out
}
