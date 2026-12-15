package qualifier

import f "fmt"

import . "github.com/planetA/askl-golang-indexer/pkg/parser/test/src/package_qualifier/lib"

// Aliased names a package through an alias, and one imported into the file's
// scope, which has no qualifier.
func Aliased() { f.Println(Hello()) }
