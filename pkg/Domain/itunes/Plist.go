// Package itunes contains parsers for the xml library-file exported from Apple's music app.
package itunes

import (
	"encoding/xml"
)

type Plist struct {
	XMLName xml.Name `xml:"plist"`
	Version string   `xml:"version,attr"`
	Dict    Dict     `xml:"dict"`
}

func (p Plist) ParseTracks() ([]Track, error) {
	tracks := make([]Track, 0)

	for _, kv := range p.Dict.Pairs {
		if kv.Key == "Tracks" && kv.Value.Type == "dict" && kv.Value.Dict != nil {
			return kv.Value.Dict.PopulateTracks()
		}
	}

	return tracks, nil
}
