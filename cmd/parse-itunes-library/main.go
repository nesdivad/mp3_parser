package main

import (
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"github.com/nesdivad/mp3_parser/pkg/domain/itunes"
	"io"
	"os"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

var pathFlag string
var writeFlag bool

func init() {
	flag.StringVar(&pathFlag, "path", "", "The path for the Library.xml-file")
	flag.BoolVar(&writeFlag, "write", false, "Write the results to stdout")
	flag.Parse()
}

func validateFlags() {
	if pathFlag == "" {
		flag.Usage()
		os.Exit(1)
	}
}

func writeStdout(data any) {
	res, err := json.MarshalIndent(data, "", "  ")
	check(err)

	_, err = fmt.Fprint(os.Stdout, string(res)+"\n")
	check(err)
}

func main() {
	validateFlags()

	file, err := os.Open(pathFlag)
	check(err)

	defer file.Close()

	contents, err := io.ReadAll(file)
	check(err)

	var plist itunes.Plist
	err = xml.Unmarshal(contents, &plist)
	check(err)

	tracks, err := plist.ParseTracks()
	check(err)

	if writeFlag {
		writeStdout(tracks)
	} else {
		validationResult := itunes.ValidateTracks(tracks)
		writeStdout(validationResult)
	}
}
