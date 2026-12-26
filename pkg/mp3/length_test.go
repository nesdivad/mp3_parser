package mp3

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"
)

// MPEG1 layer III, 128 kbps, 44100 Hz, stereo: 417 bytes and 1152 samples per frame.
var frameHeaderBytes = []byte{0xFF, 0xFB, 0x90, 0x00}

const frameSize = 417

func frame() []byte {
	return append(bytes.Clone(frameHeaderBytes), make([]byte, frameSize-4)...)
}

func frames(n int) []byte {
	return bytes.Repeat(frame(), n)
}

func id3v2(size byte) []byte {
	return append([]byte{'I', 'D', '3', 3, 0, 0, 0, 0, 0, size}, make([]byte, size)...)
}

func id3v1() []byte {
	return append([]byte("TAG"), make([]byte, 125)...)
}

func xingFrame(id string, flags, frameCount uint32) []byte {
	f := frame()
	copy(f[36:], id)
	binary.BigEndian.PutUint32(f[40:], flags)
	binary.BigEndian.PutUint32(f[44:], frameCount)
	return f
}

func vbriFrame(frameCount uint32) []byte {
	f := frame()
	copy(f[36:], "VBRI")
	binary.BigEndian.PutUint32(f[50:], frameCount)
	return f
}

func join(parts ...[]byte) []byte {
	return bytes.Join(parts, nil)
}

func TestParse_Length(t *testing.T) {
	// 1000 frames of 417 bytes at 128 kbps: 417000 * 8 / 128000 s.
	const cbrLength = 26063

	tests := []struct {
		name string
		file []byte
		want int
	}{
		// 10000 frames * 1152 samples / 44100 Hz.
		{"Xing", join(id3v2(0), xingFrame("Xing", 0x01, 10000), frames(2)), 261224},
		{"Info", join(id3v2(0), xingFrame("Info", 0x03, 10000), frames(2)), 261224},
		{"VBRI", join(id3v2(0), vbriFrame(10000), frames(2)), 261224},
		{"Xing without frame count", join(id3v2(0), xingFrame("Xing", 0x02, 10000), frames(999)), cbrLength},
		{"CBR", join(id3v2(0), frames(1000)), cbrLength},
		{"CBR with ID3 tags", join(id3v2(100), frames(1000), id3v1()), cbrLength},
		{"CBR with padding before audio", join(id3v2(0), make([]byte, 300), frames(1000)), cbrLength},
		{"CBR shorter than the scan buffer", join(id3v2(0), frames(10), id3v1()), 261},
		{"no audio", id3v2(20), 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			readers := map[string]io.Reader{
				"seekable": bytes.NewReader(tt.file),
				"stream":   io.MultiReader(bytes.NewReader(tt.file)),
			}
			for kind, r := range readers {
				track, err := Parse(r)
				if err != nil {
					t.Fatalf("%s: unexpected error: %v", kind, err)
				}
				if got := track.AudioProperties.Length; got != tt.want {
					t.Errorf("%s: expected length %d ms, got %d", kind, tt.want, got)
				}
			}
		})
	}
}

func TestParse_LengthKeepsTLENWithoutAudio(t *testing.T) {
	tlen := []byte{'T', 'L', 'E', 'N', 0, 0, 0, 5, 0, 0, 0, '1', '2', '3', '4'}
	file := append([]byte{'I', 'D', '3', 3, 0, 0, 0, 0, 0, byte(len(tlen))}, tlen...)

	track, err := Parse(bytes.NewReader(file))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := track.AudioProperties.Length; got != 1234 {
		t.Errorf("expected length 1234 ms, got %d", got)
	}
}

func TestParseFrameHeader(t *testing.T) {
	tests := []struct {
		name            string
		header          []byte
		bitrate         int
		sampleRate      int
		samplesPerFrame int
		size            int
	}{
		{"MPEG1 layer III with padding", []byte{0xFF, 0xFB, 0x92, 0x00}, 128000, 44100, 1152, 418},
		{"MPEG2 layer III", []byte{0xFF, 0xF3, 0x80, 0xC0}, 64000, 22050, 576, 208},
		{"MPEG2.5 layer III", []byte{0xFF, 0xE3, 0x40, 0x00}, 32000, 11025, 576, 208},
		{"MPEG1 layer II", []byte{0xFF, 0xFD, 0xA4, 0x00}, 192000, 48000, 1152, 576},
		{"MPEG1 layer I", []byte{0xFF, 0xFF, 0xC8, 0x00}, 384000, 32000, 384, 576},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, ok := parseFrameHeader(tt.header)
			if !ok {
				t.Fatal("expected a valid frame header")
			}
			if h.bitrate != tt.bitrate || h.sampleRate != tt.sampleRate || h.samplesPerFrame != tt.samplesPerFrame || h.size != tt.size {
				t.Errorf("got bitrate=%d sampleRate=%d samplesPerFrame=%d size=%d", h.bitrate, h.sampleRate, h.samplesPerFrame, h.size)
			}
		})
	}

	for _, invalid := range [][]byte{
		{0xFF, 0xFB, 0x00, 0x00}, // free bitrate
		{0xFF, 0xFB, 0xF0, 0x00}, // bad bitrate
		{0xFF, 0xFB, 0x9C, 0x00}, // reserved sample rate
		{0xFF, 0xEB, 0x90, 0x00}, // reserved version
		{0xFF, 0xF9, 0x90, 0x00}, // reserved layer
		{0x49, 0x44, 0x33, 0x03}, // no sync
	} {
		if _, ok := parseFrameHeader(invalid); ok {
			t.Errorf("expected % X to be rejected", invalid)
		}
	}
}
