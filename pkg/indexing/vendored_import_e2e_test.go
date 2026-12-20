package indexing

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/planetA/askl-golang-indexer/pkg/indexpb"
)

// importTargets indexes root and returns, for every import of path written in
// the file importing, the reference's token and the directories its target
// package's MODULE symbol has instances in -- that is, where the indexed
// package that the reference points at lives.
func importTargets(t *testing.T, root, importing, path string) (tokens []string, targetDirs [][]string) {
	t.Helper()
	indexPath := filepath.Join(t.TempDir(), "index.pb")
	if err := ParseModules([]string{root}, root, Options{ProjectName: "vendored-e2e", IndexPath: indexPath}); err != nil {
		t.Fatalf("ParseModules: %v", err)
	}
	project := readIndexProject(t, indexPath)

	symbols := map[int64]*indexpb.Symbol{}
	for _, s := range project.Symbols {
		symbols[s.LocalId] = s
	}
	dirsOf := map[int64][]string{}
	for _, obj := range project.Objects {
		for _, inst := range obj.SymbolInstances {
			if symbols[inst.SymbolLocalId].GetType() == indexpb.SymbolType_MODULE {
				dirsOf[inst.SymbolLocalId] = append(dirsOf[inst.SymbolLocalId], filepath.Dir(obj.FilesystemPath))
			}
		}
	}

	found := false
	for _, obj := range project.Objects {
		if obj.FilesystemPath != importing {
			continue
		}
		found = true
		for _, ref := range obj.Refs {
			to := symbols[ref.ToSymbolLocalId]
			if to.GetType() != indexpb.SymbolType_MODULE {
				continue
			}
			full := ""
			if ref.Full != nil {
				full = string(obj.Content[ref.Full.Start:ref.Full.End])
			}
			if !strings.Contains(full, `"`+path+`"`) {
				continue
			}
			tokens = append(tokens, string(obj.Content[ref.FromOffsetStart:ref.FromOffsetEnd]))
			targetDirs = append(targetDirs, dirsOf[ref.ToSymbolLocalId])
		}
	}
	if !found {
		t.Fatalf("the index holds no object %s", importing)
	}
	return tokens, targetDirs
}

// assertImportOfVendored checks that the one import of path in importing is a
// reference at the path as written, to a package whose files all lie in
// vendored: the vendored copy, which the index holds.
func assertImportOfVendored(t *testing.T, root, importing, path, vendored string) {
	t.Helper()
	tokens, targetDirs := importTargets(t, root, importing, path)
	if len(tokens) != 1 {
		t.Fatalf("%s: want one reference for the import of %q, got %d: %q (a reference to a package the index does not hold is dropped)",
			importing, path, len(tokens), tokens)
	}
	if want := `"` + path + `"`; tokens[0] != want {
		t.Errorf("%s: the import's reference is at %q, want the import path %q", importing, tokens[0], want)
	}
	if len(targetDirs[0]) == 0 {
		t.Errorf("%s: the import of %q points at a package with no files in the index", importing, path)
	}
	for _, dir := range targetDirs[0] {
		if dir != vendored {
			t.Errorf("%s: the import of %q points at a package with a file in %s, want the vendored %s",
				importing, path, dir, vendored)
		}
	}
}

// TestAVendoredImportIsAReferenceToTheVendoredPackage indexes a module that
// vendors its one dependency.
//
// AN IMPORT IS A REFERENCE AT ITS PATH, TO THE PACKAGE IT RESOLVED TO.  With a
// vendor directory, `d "example.com/dep"` resolves to vendor/example.com/dep;
// the reference sits at `"example.com/dep"` (not the whole spec, alias
// included) and points at the package the index holds there.
func TestAVendoredImportIsAReferenceToTheVendoredPackage(t *testing.T) {
	root := mustAbs(t, filepath.Join(repoRoot(t), "pkg", "parser", "test", "src", "vendored_import"))
	assertImportOfVendored(t, root, filepath.Join(root, "main.go"), "example.com/dep",
		filepath.Join(root, "vendor", "example.com", "dep"))
}

// TestAStandardLibraryVendoredImportIsAReferenceToTheVendoredPackage indexes
// the standard library's net package.
//
// In module mode a project's vendored package keeps the path it is imported
// by, so the case above resolves to what is written.  The standard library is
// where the two differ: net's `"golang.org/x/net/dns/dnsmessage"` resolves to
// the package `vendor/golang.org/x/net/dns/dnsmessage`.  Looked up by the path
// as written, the import names a package the index does not hold (or a
// project's own copy of x/net) instead of the vendored one.
//
// net is indexed without cgo, as the indexer is run: with cgo on, its
// references to C symbols do not resolve and the indexer stops.
func TestAStandardLibraryVendoredImportIsAReferenceToTheVendoredPackage(t *testing.T) {
	t.Setenv("CGO_ENABLED", "0")
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatalf("go env GOROOT: %v", err)
	}
	src := filepath.Join(strings.TrimSpace(string(out)), "src")
	root := filepath.Join(src, "net")
	assertImportOfVendored(t, root, filepath.Join(root, "dnsclient.go"), "golang.org/x/net/dns/dnsmessage",
		filepath.Join(src, "vendor", "golang.org", "x", "net", "dns", "dnsmessage"))
}
