package bodies

import _ "unsafe"

// Run has a body.
func Run() int { return Single + f() + g() }

// A function written elsewhere has no body here.
//
//go:linkname nanotime runtime.nanotime
func nanotime() int64

type Reader interface {
	Read(p []byte) (int, error)
	Close() error
}

// Use takes an interface written in place: its method is a field too.
func Use(x interface{ Has(int) bool }) bool { return x.Has(1) }

var Single = 1

var Pair1, Pair2 = f(), g()

var Bare1, Bare2 int

var Typed Reader

const (
	First = iota
	Second
)

func f() int { return 1 }

func g() int { return 2 }
