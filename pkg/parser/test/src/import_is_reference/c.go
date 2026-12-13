package importer

import (
	. "github.com/planetA/askl-golang-indexer/pkg/parser/test/src/import_is_reference/lib"
	h "github.com/planetA/askl-golang-indexer/pkg/parser/test/src/import_is_reference/lib"
)

// Twice imports the sibling twice in one file: into the file's scope and under
// another alias.
func Twice() string { return Hello() + h.Hello() }
