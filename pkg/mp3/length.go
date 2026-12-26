package mp3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
)

const (
	// scanLimit is how far past the ID3v2 tag the first MPEG frame is searched for.
	scanLimit = 64 * 1024
	id3v1Size = 128
)

var (
	bitratesKbps = [5][16]int{
		{0, 32, 64, 96, 128, 160, 192, 224, 256, 288, 320, 352, 384, 416, 448}, // MPEG1 layer I
		{0, 32, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 384},    // MPEG1 layer II
		{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320},     // MPEG1 layer III
		{0, 32, 48, 56, 64, 80, 96, 112, 128, 144, 160, 176, 192, 224, 256},    // MPEG2/2.5 layer I
		{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160},         // MPEG2/2.5 layer II and III
	}
	sampleRates = [3]int{44100, 48000, 32000} // MPEG1; halved for MPEG2, quartered for MPEG2.5
)

type frameHeader struct {
	mpeg1           bool
	layer           int
	bitrate         int // bits per second
	sampleRate      int
	samplesPerFrame int
	size            int // frame size in bytes, header included
	mono            bool
}

func parseFrameHeader(b []byte) (frameHeader, bool) {
	if len(b) < 4 || b[0] != 0xFF || b[1]&0xE0 != 0xE0 {
		return frameHeader{}, false
	}

	version := b[1] >> 3 & 0x03 // 0 = MPEG2.5, 2 = MPEG2, 3 = MPEG1
	layerBits := b[1] >> 1 & 0x03
	bitrateIndex := b[2] >> 4
	sampleRateIndex := b[2] >> 2 & 0x03
	// Bitrate index 0 (free format) is not supported.
	if version == 1 || layerBits == 0 || bitrateIndex == 0 || bitrateIndex == 15 || sampleRateIndex == 3 {
		return frameHeader{}, false
	}

	h := frameHeader{
		mpeg1:      version == 3,
		layer:      4 - int(layerBits),
		sampleRate: sampleRates[sampleRateIndex],
		mono:       b[3]>>6 == 3,
	}
	padding := int(b[2] >> 1 & 0x01)

	table := h.layer - 1
	if !h.mpeg1 {
		table = min(h.layer+2, 4)
		h.sampleRate /= 2
		if version == 0 {
			h.sampleRate /= 2
		}
	}
	h.bitrate = bitratesKbps[table][bitrateIndex] * 1000

	switch {
	case h.layer == 1:
		h.samplesPerFrame = 384
		h.size = (12*h.bitrate/h.sampleRate + padding) * 4
	case h.layer == 3 && !h.mpeg1:
		h.samplesPerFrame = 576
		h.size = 72*h.bitrate/h.sampleRate + padding
	default:
		h.samplesPerFrame = 1152
		h.size = 144*h.bitrate/h.sampleRate + padding
	}

	return h, true
}

// findFirstFrame returns the offset of the first MPEG frame in b. A candidate
// is only accepted if it is followed by another frame of the same kind, unless
// b ends before the next frame starts.
func findFirstFrame(b []byte) (int, frameHeader, bool) {
	for i := 0; i+4 <= len(b); i++ {
		h, ok := parseFrameHeader(b[i:])
		if !ok {
			continue
		}

		if next := i + h.size; next+4 <= len(b) {
			n, ok := parseFrameHeader(b[next:])
			if !ok || n.mpeg1 != h.mpeg1 || n.layer != h.layer || n.sampleRate != h.sampleRate {
				continue
			}
		}

		return i, h, true
	}

	return 0, frameHeader{}, false
}

// vbrFrameCount returns the number of frames given by a Xing/Info or VBRI
// header in frame, which starts at the MPEG frame header.
func vbrFrameCount(frame []byte, h frameHeader) (uint32, bool) {
	sideInfo := 32
	switch {
	case h.mpeg1 && h.mono, !h.mpeg1 && !h.mono:
		sideInfo = 17
	case !h.mpeg1 && h.mono:
		sideInfo = 9
	}

	if xing := 4 + sideInfo; len(frame) >= xing+12 {
		id := string(frame[xing : xing+4])
		hasFrames := binary.BigEndian.Uint32(frame[xing+4:xing+8])&0x01 != 0
		if (id == "Xing" || id == "Info") && hasFrames {
			return binary.BigEndian.Uint32(frame[xing+8 : xing+12]), true
		}
	}

	// VBRI is always 32 bytes after the frame header; the frame count follows
	// version, delay, quality (2 bytes each) and the byte count (4 bytes).
	const vbri = 4 + 32
	if len(frame) >= vbri+18 && string(frame[vbri:vbri+4]) == "VBRI" {
		return binary.BigEndian.Uint32(frame[vbri+14 : vbri+18]), true
	}

	return 0, false
}

// readLength returns the length in milliseconds of the MPEG audio in r, which
// must be positioned right after the ID3v2 tag. It returns 0 if no MPEG frame
// is found.
func readLength(r io.Reader) (int, error) {
	buf := make([]byte, scanLimit)
	n, err := io.ReadFull(r, buf)
	atEOF := errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
	if err != nil && !atEOF {
		return 0, err
	}
	buf = buf[:n]

	start, h, ok := findFirstFrame(buf)
	if !ok {
		return 0, nil
	}

	if frames, ok := vbrFrameCount(buf[start:], h); ok && frames > 0 {
		samples := int64(frames) * int64(h.samplesPerFrame)
		return int((samples*1000 + int64(h.sampleRate)/2) / int64(h.sampleRate)), nil
	}

	audioSize := int64(len(buf) - start)
	tail := buf[max(0, len(buf)-id3v1Size):]
	if !atEOF {
		rest, restTail, err := drain(r)
		if err != nil {
			return 0, err
		}
		audioSize += rest
		tail = append(tail, restTail...)
		tail = tail[max(0, len(tail)-id3v1Size):]
	}

	if audioSize >= id3v1Size && len(tail) == id3v1Size && bytes.HasPrefix(tail, []byte("TAG")) {
		audioSize -= id3v1Size
	}

	return int((audioSize*8*1000 + int64(h.bitrate)/2) / int64(h.bitrate)), nil
}

// drain consumes the rest of r and returns the number of bytes consumed along
// with the last (up to) 128 of them. Seekable readers are not read in full.
func drain(r io.Reader) (int64, []byte, error) {
	var size int64

	if s, ok := r.(io.Seeker); ok {
		if cur, err := s.Seek(0, io.SeekCurrent); err == nil {
			end, err := s.Seek(0, io.SeekEnd)
			if err != nil {
				return 0, nil, err
			}
			skipped := max(0, end-cur-id3v1Size)
			if _, err := s.Seek(cur+skipped, io.SeekStart); err != nil {
				return 0, nil, err
			}
			size = skipped
		}
	}

	var tail []byte
	chunk := make([]byte, 32*1024)
	for {
		n, err := r.Read(chunk)
		size += int64(n)
		tail = append(tail, chunk[:n]...)
		tail = tail[max(0, len(tail)-id3v1Size):]
		if err == io.EOF {
			return size, tail, nil
		}
		if err != nil {
			return 0, nil, err
		}
	}
}
