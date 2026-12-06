package domain

import (
	"testing"

	id3 "github.com/nesdivad/mp3_parser/pkg/id3"
)

func TestNewTrackMapsNumericYear(t *testing.T) {
	track := NewTrack([]id3.BaseTag{
		&id3.NumberFrame{Type: "TYER", Data: 2018},
	})

	if track.Year != 2018 {
		t.Errorf("expected year 2018, got %d", track.Year)
	}
}

func TestNewTrackMapsTrackPosition(t *testing.T) {
	tests := []struct {
		name     string
		data     []string
		position int
		total    int
	}{
		{name: "position only", data: []string{"02"}, position: 2},
		{name: "position and total", data: []string{"02/12"}, position: 2, total: 12},
		{name: "v2.3 split position and total", data: []string{"02", "12"}, position: 2, total: 12},
		{name: "trailing NUL", data: []string{"02\x00/12\x00"}, position: 2, total: 12},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			track := NewTrack([]id3.BaseTag{
				&id3.TextSliceFrame{Type: "TRCK", Data: test.data},
			})

			if track.TrackPosition != test.position {
				t.Errorf("expected track position %d, got %d", test.position, track.TrackPosition)
			}
			if track.TrackTotal != test.total {
				t.Errorf("expected track total %d, got %d", test.total, track.TrackTotal)
			}
		})
	}
}
