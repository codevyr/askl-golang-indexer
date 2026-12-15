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

// moduleReferencesOf indexes one fixture package and returns every reference
// written in its files whose target is a package, as
// "file [start,end) `token` -> package [roles] in `full` from owner", sorted.
// The owner is the symbol the engine reads the reference as coming from: the
// instance one step out whose DFS interval holds it.
func moduleReferencesOf(testDir string) []string {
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
			if to.Type != indexpb.SymbolType_MODULE {
				continue
			}
			full := "-"
			if ref.Full != nil {
				full = string(obj.Content[ref.Full.Start:ref.Full.End])
			}
			owner := "-"
			for _, inst := range obj.SymbolInstances {
				if inst.NestingLevel+1 == ref.NestingLevel && inst.DfsEnter < ref.DfsEnter &&
					ref.DfsEnter <= inst.DfsExit {
					owner = symbolByID[inst.SymbolLocalId].Type.String() + " " +
						strings.ReplaceAll(symbolByID[inst.SymbolLocalId].Name, importPath, "")
				}
			}
			if strings.HasPrefix(owner, "FILE ") {
				owner = "FILE"
			}
			said = append(said, fmt.Sprintf("%s [%d,%d) `%s` -> %s [%s] in `%s` from %s",
				filepath.Base(obj.FilesystemPath), ref.FromOffsetStart, ref.FromOffsetEnd,
				strings.ReplaceAll(string(obj.Content[ref.FromOffsetStart:ref.FromOffsetEnd]), importPath, ""),
				strings.ReplaceAll(to.Name, importPath, ""),
				index.Roles(ref.Roles),
				strings.ReplaceAll(full, importPath, ""),
				owner))
		}
	}
	slices.Sort(said)
	return said
}

var _ = Describe("A package qualifier", func() {
	// EVERY USE OF A PACKAGE NAME IS A REFERENCE TO THAT PACKAGE, standing at
	// the name's token, from whatever encloses it: `fmt` in `fmt.Println` is a
	// reference to package fmt from the function whose body it is in, as
	// `Println` is a reference to the function.  The package is the one the
	// name was resolved to, so an alias (`f.Println`) refers to fmt.  No role:
	// the qualifier is not called, written or taken; it names the package, as
	// the import does.  The full span is the qualified identifier.  A
	// dot-import has no qualifier token and writes nothing more than the
	// import; a selector on a variable (`x.Field`) names no package.
	It("is a reference at its token to the package, from what encloses it", func() {
		Expect(moduleReferencesOf("package_qualifier")).To(Equal([]string{
			"a.go [196,199) `fmt` -> fmt [-] in `fmt.Println` from FUNCTION package_qualifier.Twice",
			"a.go [214,217) `fmt` -> fmt [-] in `fmt.Println` from FUNCTION package_qualifier.Twice",
			"a.go [29,34) `\"fmt\"` -> fmt [-] in `\"fmt\"` from FILE",
			"a.go [305,307) `io` -> io [-] in `io.Writer` from FUNCTION package_qualifier.Sink",
			"a.go [36,40) `\"io\"` -> io [-] in `\"io\"` from FILE",
			"a.go [399,401) `io` -> io [-] in `io.Writer` from TYPE package_qualifier.Holder",
			"a.go [43,125) `\"package_qualifier/lib\"` -> package_qualifier/lib [-] in `\"package_qualifier/lib\"` from FILE",
			"a.go [480,483) `lib` -> package_qualifier/lib [-] in `lib.Value` from DATA package_qualifier.Copied",
			"a.go [591,594) `lib` -> package_qualifier/lib [-] in `lib.Default` from FUNCTION package_qualifier.Methods",
			"a.go [613,616) `lib` -> package_qualifier/lib [-] in `lib.T` from FUNCTION package_qualifier.Methods",
			"b.go [257,258) `f` -> fmt [-] in `f.Println` from FUNCTION package_qualifier.Aliased",
			"b.go [28,33) `\"fmt\"` -> fmt [-] in `f \"fmt\"` from FILE",
			"b.go [44,126) `\"package_qualifier/lib\"` -> package_qualifier/lib [-] in `. \"package_qualifier/lib\"` from FILE",
		}))
	})
})
