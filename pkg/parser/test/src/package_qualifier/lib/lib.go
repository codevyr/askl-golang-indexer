package lib

// Value is a package-level value.
var Value = 1

// T has a method.
type T struct{}

// Run does nothing.
func (T) Run() {}

// Default is a value of T.
var Default T

// Hello says hello.
func Hello() string { return "hello" }
