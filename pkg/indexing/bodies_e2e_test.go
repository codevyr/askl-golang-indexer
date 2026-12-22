package indexing

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/planetA/askl-golang-indexer/pkg/indexpb"
)

// TestEveryPlaceStatesItsBody runs the whole pipeline over a module whose
// repository also holds a file the parser never reads, and checks the content
// span of every file, directory and module instance in the index as written:
// a parsed file's body is its whole text, a git-only file has none, a
// directory's or module's place in a file is always its extent (the directory
// does hold the file, read or not), and a directory's own sentinel row has an
// EMPTY span -- present, start == end -- which the wire must keep apart from
// an absent one.  The project says that it states bodies.
func TestEveryPlaceStatesItsBody(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	write("go.mod", "module example.com/m\n\ngo 1.21\n")
	write("main.go", "package main\n\nfunc main() {}\n")
	write("docs/notes.txt", "a file only git lists\n")
	write("docs/EMPTY", "")

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("git %v failed (%v), skipping: %s", args, err, out)
		}
	}
	run("init", "-q")
	run("add", ".")
	run("commit", "-qm", "init")

	indexPath := filepath.Join(t.TempDir(), "index.pb")
	if err := ParseModules([]string{root}, root, Options{
		ProjectName:     "bodies",
		IndexPath:       indexPath,
		ParseTypes:      true,
		IncludeGitFiles: true,
	}); err != nil {
		t.Fatalf("ParseModules: %v", err)
	}
	payload, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	var project indexpb.Project
	if err := proto.Unmarshal(payload, &project); err != nil {
		t.Fatalf("unmarshal index: %v", err)
	}

	// The Go indexer writes the whole project as one Project message; that
	// message is every "chunk" there is.
	if !project.StatesBodies {
		t.Errorf("the project does not state that it states bodies")
	}

	symByID := make(map[int64]*indexpb.Symbol, len(project.Symbols))
	for _, s := range project.Symbols {
		symByID[s.LocalId] = s
	}
	span := func(sp *indexpb.Span) string {
		if sp == nil {
			return "none"
		}
		return fmt.Sprintf("[%d,%d)", sp.Start, sp.End)
	}
	extent := func(i *indexpb.SymbolInstance) string {
		return fmt.Sprintf("[%d,%d)", i.StartOffset, i.EndOffset)
	}

	seen := map[string]bool{}
	for _, obj := range project.Objects {
		parsed := obj.Filetype != "directory" && filepath.Ext(obj.FilesystemPath) == ".go"
		for _, i := range obj.SymbolInstances {
			sym := symByID[i.SymbolLocalId]
			if sym == nil {
				t.Fatalf("%s: an instance of unknown symbol %d", obj.FilesystemPath, i.SymbolLocalId)
			}
			what := obj.FilesystemPath + ": " + sym.Type.String() + " " + sym.Name
			switch sym.Type {
			case indexpb.SymbolType_FILE:
				want := "none"
				if parsed {
					want = fmt.Sprintf("[0,%d)", len(obj.Content))
					seen["parsed file"] = true
				} else {
					seen["git-only file"] = true
				}
				if got := span(i.Content); got != want {
					t.Errorf("%s: content %s, want %s", what, got, want)
				}
			case indexpb.SymbolType_DIRECTORY:
				if i.InstanceType == indexpb.InstanceType_SENTINEL {
					seen["sentinel"] = true
					if got := span(i.Content); got != "[0,0)" {
						t.Errorf("%s: sentinel content %s, want the empty span [0,0)", what, got)
					}
					continue
				}
				if parsed {
					seen["directory row of a parsed file"] = true
				} else {
					seen["directory row of a git-only file"] = true
				}
				if got := span(i.Content); got != extent(i) {
					t.Errorf("%s: containment content %s, want its extent %s", what, got, extent(i))
				}
			case indexpb.SymbolType_MODULE:
				seen["module row"] = true
				if got := span(i.Content); got != extent(i) {
					t.Errorf("%s: containment content %s, want its extent %s", what, got, extent(i))
				}
			}
		}
	}
	for _, kind := range []string{
		"parsed file", "git-only file", "sentinel", "module row",
		"directory row of a parsed file", "directory row of a git-only file",
	} {
		if !seen[kind] {
			t.Errorf("the index holds no %s, so its content was never checked", kind)
		}
	}
}
