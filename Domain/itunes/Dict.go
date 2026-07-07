package itunes

import (
	"encoding/xml"
	"io"
)

type Dict struct {
	Pairs []KeyValuePair
}

func (d *Dict) PopulateTracks() ([]Track, error) {
	tracks := make([]Track, 0)
	for _, pair := range d.Pairs {
		if pair.Value.Type == "dict" && pair.Value.Dict != nil {
			track, err := CreateTrack(pair.Value.Dict)
			if err != nil {
				return tracks, err
			}

			tracks = append(tracks, track)
		}
	}

	return tracks, nil
}

func (d *Dict) UnmarshalXML(dec *xml.Decoder, start xml.StartElement) error {
	var currentKey string

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}

		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "key":
				var k string
				if err := dec.DecodeElement(&k, &t); err != nil {
					return err
				}
				currentKey = k
			case "dict":
				var subDict Dict
				if err := subDict.UnmarshalXML(dec, t); err != nil {
					return err
				}
				d.Pairs = append(d.Pairs, KeyValuePair{
					Key:   currentKey,
					Value: ValueRaw{Type: "dict", Dict: &subDict},
				})
			default:
				var text string
				dec.DecodeElement(&text, &t)

				d.Pairs = append(d.Pairs, KeyValuePair{
					Key:   currentKey,
					Value: ValueRaw{Type: t.Name.Local, Text: text},
				})
			}
		case xml.EndElement:
			if t.Name.Local == start.Name.Local {
				return nil
			}
		}
	}

	return nil
}
