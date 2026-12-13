package importer

import l "github.com/planetA/askl-golang-indexer/pkg/parser/test/src/import_is_reference/lib"

import _ "unsafe"

// Aliased imports the sibling under an alias, and a package for its effects.
func Aliased() string { return l.Hello() }
