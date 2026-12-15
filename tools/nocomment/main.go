// Command nocomment enforces this repo's default-deny comment policy.
//
// Every comment must earn its place. A comment group passes when it is one
// of the structural kinds below, or when its normalized text is in the
// allowed map in THIS file. Everything else fails the gate.
//
// Structural kinds (no allowlist entry needed):
//
//   - A //go: build directive or //go:embed pragma.
//   - A URL (http:// or https://) in the comment line. These link to an
//     external source of truth the code cannot express inline.
//   - A doc comment on an exported symbol of the importable clock package.
//     The app has no internal clock package, so its exported surface is a
//     public API contract and doc comments carry it. The package clause doc
//     counts as such a doc.
//
// The allowed map holds every other comment that survived the big
// no-comment pass, each keyed by its normalized text and carrying the reason
// it exists. To add a comment, add its exact normalized text here with a
// real reason. To weaken the policy, argue the policy; do not grow the list
// to dodge it.
//
// The tool skips its own directory: the policy governs app and test code,
// not build machinery. The gate test in this package runs the same walk over
// the whole repo, so go test ./... enforces the policy locally and in CI.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// allowed maps a normalized comment-group body to the reason it is allowed.
// The key is the comment with every //, /*, */ and * marker stripped, lines
// joined with a single space, and surrounding whitespace trimmed.
var allowed = map[string]string{
	"Every build arms the next boundary. A frame that schedules nothing clears the timer the previous build armed, so a rebuild between ticks would stop the clock. The runtime keeps one timer, and its earliest time wins, so this still arms each boundary once.": "mygo's armTimer cancels the host timer on a build that schedules nothing; each build must re-arm or the clock freezes. Proven in mygo v0.11.1 ui/runtime.go.",
	"Plain go builds carry no package version; packaged mygo builds report the version from mygo.json instead.":                                                                                                                                                      "Only mygo build injects packageVersion (cmd/mygo/build.go); plain go build leaves App.Version() empty. Proven against mygo v0.11.1.",
	"Migration from 0.2.0: its \"dark\": true was an explicit dark override. \"dark\": false was written on every save, including untouched defaults, so it cannot be distinguished from \"never chose\"; treat it as no override and follow the system.":            "0.2.0's storedPrefs.Dark had no omitempty, so every save wrote dark:false. User files on disk; the migration is un-reshapeable.",
	"Vertically centering text in MyGo needs one systematic rule rather than per-widget fudge factors: ui.Text sits in a line box whose glyphs render about 1px below the box center at the small sizes this app uses, so centeredUI raises it. Custom-painted text used to measure the line box height and subtract half, but MyGo's RichText keeps a strut at the theme size for spans smaller than it, making short labels look low. drawCenteredSpan shapes the span with its own font instead and places its baseline a fixed fraction of the font size below the target visual center, which centers Latin capitals/digits and CJK glyphs to within about half a pixel.": "mygo's RichText keeps a theme-size strut for spans smaller than it (internal/text/layout.go metricsOf). Foreign framework contract.",
	"Fonts with deep descender metrics (the handwritten script face) carry their glyphs at a different height above the baseline; compensate proportionally to the measured descent.":                                     "The script font's descent moves glyphs above the baseline; the ratio compensation is tuned to its measured metrics.",
	"Menu checkbox toggles its Checked state before Click; the widget is updated to match.":                                                                                                                               "mygo's menuItemClicked calls SetChecked before Click (menu.go). Test depends on that order.",
	"A rebuild between boundaries must keep the timer armed. MyGo's armTimer clears the host timer on any build that schedules none, so skipping the re-arm would freeze the clock at :42.":                               "Same mygo armTimer contract as the main.go re-arm note; kept next to the test that depends on it.",
	"A retarget starts from the currently interpolated hands, so a frame at a switch may match the previous one. Allow two identical frames per switch.":                                                                  "Documents the retarget tolerance derivation so the replaced magic fraction stays explainable.",
	"The EU changes clocks at 01:00 UTC. On 2026-03-29 that is 02:00 CET jumping to 03:00 CEST, so 01:30 UTC is 03:30 CEST.":                                                                                              "EU DST rules from the embedded tzdata; the expected wall times are not derivable from code.",
	"On 2026-10-25 01:00 UTC, 03:00 CEST falls back to 02:00 CET. At 00:30 UTC the change has not happened, so CEST shows 02:30; at 01:30 UTC it has, so CET also shows 02:30. Both are correct, with different offsets.": "EU DST rules from the embedded tzdata; the two correct 02:30 readings need the offset distinction.",
}

var url = regexp.MustCompile(`https?://`)

// body normalizes one comment to its comparable text.
func body(c *ast.Comment) string {
	t := c.Text
	if strings.HasPrefix(t, "/*") {
		t = strings.TrimSuffix(strings.TrimPrefix(t, "/*"), "*/")
	} else {
		t = strings.TrimPrefix(t, "//")
	}
	return strings.TrimSpace(t)
}

// groupBody normalizes the whole group: each line's body with leading * and
// - markers stripped, empty lines dropped, joined with a single space.
func groupBody(g *ast.CommentGroup) string {
	var lines []string
	for _, c := range g.List {
		b := body(c)
		b = strings.TrimLeft(b, "*")
		b = strings.TrimLeft(b, "-")
		b = strings.TrimSpace(b)
		if b != "" {
			lines = append(lines, b)
		}
	}
	return strings.Join(lines, " ")
}

// docOnExported reports whether the group is the doc comment of an exported
// symbol of the file, the package clause doc, or the doc of an exported
// field of an exported type in the importable clock package.
func docOnExported(f *ast.File, g *ast.CommentGroup) bool {
	if f.Doc == g {
		return true
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Doc == g && d.Name.IsExported() {
				return true
			}
		case *ast.GenDecl:
			if d.Doc == g {
				for _, spec := range d.Specs {
					if specExported(spec) {
						return true
					}
				}
			}
			for _, spec := range d.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok && ts.Name.IsExported() {
					if ts.Doc == g {
						return true
					}
					// The doc of an exported field of an exported struct type
					// carries the API contract too.
					if st, ok := ts.Type.(*ast.StructType); ok {
						for _, field := range st.Fields.List {
							if field.Doc == g && fieldExported(field) {
								return true
							}
						}
					}
				}
			}
		}
	}
	return false
}

func fieldExported(field *ast.Field) bool {
	return len(field.Names) > 0 && field.Names[0].IsExported()
}

func specExported(spec ast.Spec) bool {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		return s.Name.IsExported()
	case *ast.ValueSpec:
		for _, n := range s.Names {
			if n.IsExported() {
				return true
			}
		}
	}
	return false
}

// fileCheck reports the failing comment groups in one file as "file:line: body".
func fileCheck(path string) []string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return []string{fmt.Sprintf("%s: parse: %v", path, err)}
	}
	isClock := f.Name.Name == "clock"
	var fails []string
	for _, g := range f.Comments {
		key := groupBody(g)
		if key == "" {
			continue
		}
		if strings.HasPrefix(key, "go:") || url.MatchString(key) {
			continue
		}
		if isClock && docOnExported(f, g) {
			continue
		}
		if allowed[key] != "" {
			continue
		}
		line := fset.Position(g.Pos()).Line
		if len(g.List) > 0 {
			line = fset.Position(g.List[0].Pos()).Line
		}
		fails = append(fails, fmt.Sprintf("%s:%d: %s", path, line, key))
	}
	return fails
}

// checkRoot walks root for .go files (skipping VCS, build, and the tools dir)
// and returns every policy failure as a formatted string.
func checkRoot(root string) []string {
	var files []string
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && (info.Name() == ".git" || info.Name() == ".build" ||
			info.Name() == "build" || info.Name() == "node_modules" || info.Name() == "tools") {
			return filepath.SkipDir
		}
		if !info.IsDir() && strings.HasSuffix(p, ".go") {
			files = append(files, p)
		}
		return nil
	})
	slices.Sort(files)
	var fails []string
	for _, p := range files {
		fails = append(fails, fileCheck(p)...)
	}
	return fails
}

// repoRoot walks up from dir until it finds go.mod.
func repoRoot(dir string) string {
	abs, err := filepath.Abs(dir)
	if err == nil {
		dir = abs
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir
		}
		dir = parent
	}
}

func main() {
	roots := os.Args[1:]
	if len(roots) == 0 {
		roots = []string{repoRoot(".")}
	}
	exit := 0
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, "nocomment:", root, err)
			exit = 1
			continue
		}
		var fails []string
		if info.IsDir() {
			fails = checkRoot(root)
		} else {
			fails = fileCheck(root)
		}
		for _, f := range fails {
			fmt.Fprintln(os.Stderr, f)
			exit = 1
		}
	}
	os.Exit(exit)
}
