package main

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"io"
	"mp3id3/pkg/Domain/itunes"
	"os"
	"slices"
)

func main() {
	file, err := os.Open("./Bibliotek.xml")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	contents, err := io.ReadAll(file)
	if err != nil {
		panic(err)
	}

	var plist itunes.Plist
	err = xml.Unmarshal(contents, &plist)
	if err != nil {
		panic(err)
	}

	tracks, err := plist.ParseTracks()
	if err != nil {
		panic(err)
	}

	slices.SortFunc(tracks, func(a, b itunes.Track) int {
		return cmp.Compare(b.PlayCount, a.PlayCount)
	})

	fmt.Printf("tracks: %v\n", tracks[:10])
}
