package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"log"

	"github.com/nutria-lang/nutriac/compiler"
)

func main() {
	flag.Parse()
	if flag.NArg() == 0 {
		log.Fatalf("usage: nutria <file.nu>")
	}

	srcFile := flag.Arg(0)
	data, err := ioutil.ReadFile(srcFile)
	if err != nil {
		log.Fatalf("read %s: %v", srcFile, err)
	}

	prog, err := compiler.Parse(srcFile, string(data))
	if err != nil {
		log.Fatalf("parse error: %v", err)
	}

	fmt.Printf("Parsed program: %+v\n", prog)
}
