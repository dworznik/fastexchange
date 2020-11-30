package perf

import (
	"fmt"
	"testing"
	"unsafe"
)

type Dupa struct {
	zbita uint64
	co    [8]byte
}

var dupa *[1]Dupa

func TestStatic(t *testing.T) {
	dupa[0].zbita = 12
	dupa = new([1]Dupa)
	dupa[0].zbita = 12
	fmt.Println(unsafe.Sizeof(*dupa))
}
