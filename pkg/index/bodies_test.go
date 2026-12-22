package index

import (
	"go/token"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/planetA/askl-golang-indexer/pkg/indexpb"
)

// TestAnEmptyBodyIsNotAnAbsentOne: an empty content span (start == end) says
// "this has a body, and it is empty"; an absent one says "this has no body".
// The two must stay apart from the parser's Spans through protoSpan and the
// wire to what a reader unmarshals, where an empty proto message could easily
// collapse into a nil one.
func TestAnEmptyBodyIsNotAnAbsentOne(t *testing.T) {
	idx, err := NewProtoIndex(WithProject("p"), WithRootPath("/src"))
	if err != nil {
		t.Fatalf("NewProtoIndex: %v", err)
	}
	defer idx.Close()

	mod, err := idx.AddModule("example.com/m")
	if err != nil {
		t.Fatalf("AddModule: %v", err)
	}
	path := "/src/m/main.go"
	fileID, err := idx.AddFile(&mod, "/src", path, "go", make([]byte, 100))
	if err != nil {
		t.Fatalf("AddFile: %v", err)
	}
	pos := func(off int) token.Position {
		return token.Position{Filename: path, Offset: off, Line: 1, Column: off + 1}
	}
	add := func(name string, start, end int, content *Span) {
		t.Helper()
		if _, _, err := idx.AddSymbol(mod, fileID, name, ScopeGlobal, SymbolTypeData,
			InstanceTypeDefinition, pos(start), pos(end), Spans{Content: content}, NoParent); err != nil {
			t.Fatalf("AddSymbol %s: %v", name, err)
		}
	}
	add("m.Empty", 10, 20, NewSpan(20, 20))
	add("m.None", 30, 40, nil)

	payload, err := idx.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var proj indexpb.Project
	if err := proto.Unmarshal(payload, &proj); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !proj.StatesBodies {
		t.Errorf("the project does not state that it states bodies")
	}
	names := map[int64]string{}
	for _, s := range proj.Symbols {
		names[s.LocalId] = s.Name
	}
	seen := map[string]bool{}
	for _, obj := range proj.Objects {
		for _, i := range obj.SymbolInstances {
			switch names[i.SymbolLocalId] {
			case "m.Empty":
				seen["m.Empty"] = true
				if i.Content == nil || i.Content.Start != 20 || i.Content.End != 20 {
					t.Errorf("m.Empty: content %v, want the empty span [20,20)", i.Content)
				}
			case "m.None":
				seen["m.None"] = true
				if i.Content != nil {
					t.Errorf("m.None: content %v, want none", i.Content)
				}
			}
		}
	}
	if !seen["m.Empty"] || !seen["m.None"] {
		t.Fatalf("the instances under test are not in the index: %v", seen)
	}
}
