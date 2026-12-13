package importer

import (
	"fmt"

	"github.com/planetA/askl-golang-indexer/pkg/parser/test/src/import_is_reference/lib"
)

// Plain imports a standard library package and a sibling package.
func Plain() { fmt.Println(lib.Hello()) }
