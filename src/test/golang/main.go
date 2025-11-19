package main

import (
	"os"

	"github.com/bitwormhole/ems"
	"github.com/starter-go/starter"
)

func main() {

	a := os.Args
	m := ems.ModuleForTest()
	i := starter.Init(a)

	i.MainModule(m)

	i.WithPanic(true).Run()
}
