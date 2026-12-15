package parser_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/planetA/askl-golang-indexer/pkg/index"
	"github.com/planetA/askl-golang-indexer/pkg/indexpb"
	"github.com/planetA/askl-golang-indexer/pkg/parser"
)

// packageReferencesOf indexes one fixture package and returns every reference
// written in its files whose target is a package, a directory or a file, as
// "file: `token` -> target [roles relation] in `full` owned by owner", sorted.
func packageReferencesOf(testDir string) []string {
	idx, err := index.NewProtoIndex(index.WithProject("test_project"))
	Expect(err).ToNot(HaveOccurred())
	defer idx.Close()

	cwd, err := os.Getwd()
	Expect(err).ToNot(HaveOccurred())
	fixtureRoot := fmt.Sprintf("%s/test/src/%s/", cwd, testDir)

	pkgParser := parser.NewParser(fixtureRoot, idx)
	defer pkgParser.Close()
	Expect(pkgParser.Load()).To(Succeed())
	Expect(pkgParser.AddPackages()).To(Succeed())
	Expect(idx.ResolveReferences()).To(Succeed())
	Expect(idx.Wait()).To(Succeed())

	project := idx.Upload()
	symbolByID := map[int64]*indexpb.Symbol{}
	for _, s := range project.Symbols {
		symbolByID[s.LocalId] = s
	}

	const importPath = "github.com/planetA/askl-golang-indexer/pkg/parser/test/src/"
	said := []string{}
	for _, obj := range project.Objects {
		if !strings.HasPrefix(obj.FilesystemPath, fixtureRoot) {
			continue
		}
		for _, ref := range obj.Refs {
			to := symbolByID[ref.ToSymbolLocalId]
			Expect(to).ToNot(BeNil())
			if to.Type != indexpb.SymbolType_MODULE && to.Type != indexpb.SymbolType_DIRECTORY &&
				to.Type != indexpb.SymbolType_FILE {
				continue
			}
			full := "-"
			if ref.Full != nil {
				full = string(obj.Content[ref.Full.Start:ref.Full.End])
			}
			// The owner, as the engine reads it: the instance one step out
			// whose DFS interval holds the reference.
			owner := "-"
			for _, inst := range obj.SymbolInstances {
				if inst.NestingLevel+1 == ref.NestingLevel && inst.DfsEnter < ref.DfsEnter &&
					ref.DfsEnter <= inst.DfsExit {
					owner = symbolByID[inst.SymbolLocalId].Type.String()
				}
			}
			said = append(said, fmt.Sprintf("%s: %s -> %s [%s %s] in %s owned by %s",
				filepath.Base(obj.FilesystemPath),
				strings.ReplaceAll(string(obj.Content[ref.FromOffsetStart:ref.FromOffsetEnd]), importPath, ""),
				strings.ReplaceAll(to.Name, importPath, ""),
				index.Roles(ref.Roles), index.Relation(ref.Relation),
				strings.ReplaceAll(full, importPath, ""),
				owner))
		}
	}
	slices.Sort(said)
	return said
}

var _ = Describe("An import", func() {
	// AN IMPORT IS A REFERENCE TO THE PACKAGE IT IMPORTS, like an `#include`
	// to the file it includes: one ordinary reference, from the importing
	// file, at the import path as it is written (quotes and all), to the
	// package's MODULE symbol.  No role, no relation.  An alias, `_` and `.`
	// change nothing but the full span, which is the whole spec.  The same
	// package imported in two files, or twice in one, is one reference per
	// import path written.  A package qualifier (`fmt` in `fmt.Println`) is a
	// reference of its own, from what encloses it (see package_qualifier_test).
	It("is a reference at its path to the package it imports", func() {
		Expect(packageReferencesOf("import_is_reference")).To(Equal([]string{
			"a.go: \"fmt\" -> fmt [- -] in \"fmt\" owned by FILE",
			"a.go: \"import_is_reference/lib\" -> import_is_reference/lib [- -] in \"import_is_reference/lib\" owned by FILE",
			"a.go: fmt -> fmt [- -] in fmt.Println owned by FUNCTION",
			"a.go: lib -> import_is_reference/lib [- -] in lib.Hello owned by FUNCTION",
			"b.go: \"import_is_reference/lib\" -> import_is_reference/lib [- -] in l \"import_is_reference/lib\" owned by FILE",
			"b.go: \"unsafe\" -> unsafe [- -] in _ \"unsafe\" owned by FILE",
			"b.go: l -> import_is_reference/lib [- -] in l.Hello owned by FUNCTION",
			"c.go: \"import_is_reference/lib\" -> import_is_reference/lib [- -] in . \"import_is_reference/lib\" owned by FILE",
			"c.go: \"import_is_reference/lib\" -> import_is_reference/lib [- -] in h \"import_is_reference/lib\" owned by FILE",
			"c.go: h -> import_is_reference/lib [- -] in h.Hello owned by FUNCTION",
		}))
	})
})
