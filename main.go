package main

import (
	"fmt"
	id3 "mp3id3/ID3"
	"os"
)

func main() {
	file, err := os.ReadFile("static_dress_-_clean.mp3")
	if err != nil {
		panic("unable to read file")
	}
	
	bHeader := file[:10]
	header, err := id3.ParseHeader(bHeader)
	if err != nil {
		panic(err)
	} else {
		fmt.Println(header.String())
	}

	if header.Flags.ExtendedHeader {
		panic("extended header is not yet implemented")
	}

	end := int(10+header.Size)
	tags := make(map[string]id3.BaseTag)

	for pos := 10; pos < end; {
		frame, err := id3.ParseTagFrame(file[pos:pos+10])
		if err != nil {
			pos = findNextFrame(file, pos+1, end)
			continue
		}

		if ctor, ok := id3.SupportedTags[frame.FrameID]; !ok ||frame.Size > 1000000 || frame.Size > uint32(end-pos-10) {
			pos = findNextFrame(file, pos+1, end)
			continue
		} else {
			nextPos := findNextFrame(file, pos+10, end)
			actualSize := nextPos - (pos + 10)

			content := file[pos+10 : pos+10+actualSize]
			pos = nextPos

			tags[frame.FrameID] = ctor(frame, content)
		}
	}

	for _, v := range tags {
		fmt.Printf("%s\n", v)
	}
}

func findNextFrame(file []byte, start, end int) int {
    for i := start; i < end-10; i++ {
		if _, ok := id3.SupportedTags[string(file[i:i+4])]; ok {
			return i
		}
    }
    return end
}
