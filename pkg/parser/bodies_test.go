package parser_test

import (
	"fmt"
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/planetA/askl-golang-indexer/pkg/index"
	"github.com/planetA/askl-golang-indexer/pkg/parser"
)

// noBody is what bodiesOf reports for an instance with no content span.
const noBody = "<none>"

const bodiesPkg = "github.com/planetA/askl-golang-indexer/pkg/parser/test/src/bodies"

// bodiesOf indexes one fixture package and returns, per symbol name and
// instance type, the text of the instance's content span (noBody where it has
// none) and of its extent.
func bodiesOf(testDir string) (content, extent map[string]string) {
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
	symbolName := map[int64]string{}
	for _, s := range project.Symbols {
		symbolName[s.LocalId] = s.Name
	}
	content, extent = map[string]string{}, map[string]string{}
	for _, obj := range project.Objects {
		if !strings.Contains(obj.FilesystemPath, "/test/src/"+testDir+"/") {
			continue
		}
		for _, inst := range obj.SymbolInstances {
			name := symbolName[inst.SymbolLocalId]
			// `(…/bodies.Reader).Read` reads `(Reader).Read`.
			name = strings.ReplaceAll(name, bodiesPkg+".", "")
			key := name + " " + inst.InstanceType.String()
			if strings.HasPrefix(name, "/") {
				key = "the path " + inst.InstanceType.String()
			}
			extent[key] = string(obj.Content[inst.StartOffset:inst.EndOffset])
			if inst.Content == nil {
				content[key] = noBody
			} else {
				content[key] = string(obj.Content[inst.Content.Start:inst.Content.End])
			}
		}
	}
	return content, extent
}

var _ = Describe("A body for every kind", func() {
	var content, extent map[string]string
	BeforeEach(func() {
		content, extent = bodiesOf("bodies")
	})

	DescribeTable("the content span of each instance",
		func(key, want string) {
			Expect(content).To(HaveKey(key), "the index has no instance %q; it has %v", key, extent)
			Expect(content[key]).To(Equal(want), "extent %q", extent[key])
		},
		Entry("a function with a body: the body", "Run DEFINITION", "{ return Single + f() + g() }"),
		Entry("a function without a body: none", "nanotime DEFINITION", noBody),
		Entry("a type: its type expression", "Reader DEFINITION",
			"interface {\n\tRead(p []byte) (int, error)\n\tClose() error\n}"),
		Entry("an interface method: its extent", "(Reader).Read DECLARATION", "Read(p []byte) (int, error)"),
		Entry("another interface method: its extent", "(Reader).Close DECLARATION", "Close() error"),
		Entry("a method of an interface written in place: its extent",
			"(interface).Has DECLARATION", "Has(int) bool"),
		Entry("a variable with a value: the value", "Single DEFINITION", "1"),
		Entry("a multi-name spec with values: the extent (the name)", "Pair1 DEFINITION", "Pair1"),
		Entry("the second name of it", "Pair2 DEFINITION", "Pair2"),
		Entry("a multi-name spec without values: the extent", "Bare1 DEFINITION", "Bare1, Bare2 int"),
		Entry("the second name of it", "Bare2 DEFINITION", "Bare1, Bare2 int"),
		Entry("`var x T`: the extent", "Typed DEFINITION", "Typed Reader"),
		Entry("a constant with a value: the value", "First DEFINITION", "iota"),
		Entry("a constant whose value is implied: the extent", "Second DEFINITION", "Second"),
		Entry("a comment: none", "Run DOCUMENTATION", noBody),
	)

	It("gives a file the parser read its whole text", func() {
		Expect(content).To(HaveKey("the path SOURCE"))
		Expect(content["the path SOURCE"]).To(Equal(extent["the path SOURCE"]))
		Expect(content["the path SOURCE"]).To(HavePrefix("package bodies\n"))
	})

	It("never gives a content span outside the instance's extent", func() {
		for key, body := range content {
			if body == noBody {
				continue
			}
			Expect(extent[key]).To(ContainSubstring(body), key)
		}
	})
})
