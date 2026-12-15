package indexing

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestOneTreeIndexesToOneOutput runs the whole pipeline several times over
// one tree and compares the written files byte for byte.
//
// ONE BINARY OVER ONE TREE WRITES ONE INDEX.  Every id is assigned, and every
// repeated field filled, in an order the source tree defines: no Go map
// iteration and no worker scheduling may reach the output.  The tree is built
// to give both a chance: several packages importing each other (a package's
// Imports is a map), several files and directories (directory symbols are
// derived from a set of paths), and enough files that workers would interleave.
func TestOneTreeIndexesToOneOutput(t *testing.T) {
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

	pkgs := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	for n, pkg := range pkgs {
		for f := range 3 {
			body := fmt.Sprintf("package %s\n\ntype T%d struct{ N int }\n\nfunc (t *T%d) Get() int { return t.N }\n\nfunc F%d(x int) int { return x + %d }\n",
				pkg, f, f, f, n)
			write(fmt.Sprintf("lib/%s/f%d.go", pkg, f), body)
		}
	}
	// Each package after the first imports every one before it.
	for n, pkg := range pkgs[1:] {
		imports, uses := "", ""
		for _, dep := range pkgs[:n+1] {
			imports += fmt.Sprintf("\t%q\n", "example.com/m/lib/"+dep)
			uses += fmt.Sprintf(" + %s.F0(x)", dep)
		}
		write(fmt.Sprintf("lib/%s/uses.go", pkg),
			fmt.Sprintf("package %s\n\nimport (\n%s)\n\nfunc Uses(x int) int { return 0%s }\n", pkg, imports, uses))
	}
	imports, uses := "", ""
	for _, dep := range pkgs {
		imports += fmt.Sprintf("\t%q\n", "example.com/m/lib/"+dep)
		uses += fmt.Sprintf(" + %s.F1(1)", dep)
	}
	write("cmd/app/main.go", fmt.Sprintf(`package main

import (
%s)

type Getter interface{ Get() int }

func main() {
	var g Getter = &alpha.T0{}
	g = &beta.T1{}
	_ = g.Get()%s
}
`, imports, uses))

	const runs = 5
	var first []byte
	for run := range runs {
		out := filepath.Join(t.TempDir(), "index.pb")
		paths, err := ResolvePackagePaths(nil, []string{filepath.Join(root, "cmd", "app")})
		if err != nil {
			t.Fatalf("resolve package paths: %v", err)
		}
		if err := ParseModules(paths, root, Options{ProjectName: "m", IndexPath: out}); err != nil {
			t.Fatalf("run %d: ParseModules: %v", run, err)
		}
		got, err := os.ReadFile(out)
		if err != nil {
			t.Fatalf("run %d: read index: %v", run, err)
		}
		if run == 0 {
			first = got
			continue
		}
		if !bytes.Equal(first, got) {
			t.Fatalf("run %d wrote %d bytes (sha256 %x), run 0 wrote %d bytes (sha256 %x): one tree must index to one output",
				run, len(got), sha256.Sum256(got), len(first), sha256.Sum256(first))
		}
	}
}
