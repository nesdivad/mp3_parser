package main

import (
	"flag"
	"fmt"

	"github.com/nesdivad/mp3_parser/pkg/m4a"
	"github.com/nesdivad/mp3_parser/pkg/mp3log"
)

var pathFlag string

func main() {
	flag.StringVar(&pathFlag, "path", "", "path to .m4a-file")
	flag.Parse()

	track, err := m4a.ParseFile(pathFlag)
	if err != nil {
		mp3log.LogError.Fatal(err)
	}

	fmt.Printf("track: %v\n", track)
}
