package main

import (
	"cmp"
	"encoding/xml"
	"flag"
	"io"
	"log"
	"mp3id3/pkg/Domain/itunes"
	"os"
	"slices"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

var pathFlag string

func init() {
	flag.StringVar(&pathFlag, "path", "", "The path for the Library.xml-file")
	flag.Parse()
}

func validateFlags() {
	if pathFlag == "" {
		flag.Usage()
		os.Exit(1)
	}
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

	slices.SortFunc(tracks, func(a, b itunes.Track) int {
		return cmp.Compare(b.PlayCount, a.PlayCount)
	})

	log.Printf("tracks: %v\n", tracks[:10])
}
