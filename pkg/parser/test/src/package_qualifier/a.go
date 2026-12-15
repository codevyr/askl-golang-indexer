package qualifier

import (
	"fmt"
	"io"

	"github.com/planetA/askl-golang-indexer/pkg/parser/test/src/package_qualifier/lib"
)

// Twice prints twice: two tokens, two references.
func Twice() {
	fmt.Println("a")
	fmt.Println("b")
}

// Sink names a type through a qualifier in its signature.
func Sink(w io.Writer) {}

// Holder names a type through a qualifier in a field.
type Holder struct {
	W io.Writer
}

// Copied is initialised from another package's value.
var Copied = lib.Value

// Methods takes a method value and a method expression through a qualifier.
func Methods() {
	v := lib.Default.Run
	e := lib.T.Run
	_, _ = v, e
}

// Plain has a field.
type Plain struct{ Field int }

// Field selects a field of a variable, which names no package.
func Field(x Plain) int { return x.Field }
