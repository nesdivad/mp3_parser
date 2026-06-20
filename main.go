package main

import (
	"bytes"
	"fmt"
	id3 "mp3id3/ID3"
	"os"
)

func main() {
	file, err := os.ReadFile("static_dress_-_clean.mp3")
	if err != nil {
		panic("unable to read file")
	}
	
	fmt.Printf("Length of file: %d\n\n", len(file))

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
	tags := make(map[string]any)

	checkIfTagExists(file[10:end], "APIC")

	for pos := 10; pos < end; {
		frame, err := id3.ParseTagFrame(file[pos:pos+10])
		if err != nil {
			pos = findNextFrame(file, pos+1, end)
			continue
		}

		if !id3.SupportedTags[frame.FrameID] {
			fmt.Printf("Tag '%s' is not supported, skipping...\n", frame.FrameID)
			pos += 10 + int(frame.Size)
			continue
		}

		fmt.Printf("Frame %s at pos %d, size %d\n", frame.FrameID, pos, frame.Size)

		nextPos := findNextFrame(file, pos+10, end)
		actualSize := nextPos - (pos + 10)

		content := file[pos+10 : pos+10+actualSize]
		pos += nextPos

		tags[frame.FrameID] = content
	}

	for k, v := range tags {
		fmt.Printf("[%s]: %s\n", k, v)
	}
}

func checkIfTagExists(tagContent []byte, tag string) {
	if idx := bytes.Index(tagContent, []byte(tag)); idx != -1 {
		fmt.Printf("APIC found at position %d (relative to tag start)\n", idx)
	} else {
		fmt.Println("APIC not found in tag")
	}
}

func findNextFrame(file []byte, start, end int) int {
    for i := start; i < end-10; i++ {
        valid := true
        for _, c := range file[i:i+4] {
            if ((c < 'A' || c > 'Z') && (c < '0' || c > '9')) {
                valid = false
                break
            }
        }
        if valid {
            return i
        }
    }
    return end
}
