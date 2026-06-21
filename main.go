package main

import (
	"fmt"
	id3 "mp3id3/ID3"
	"os"
	"path/filepath"
	"strings"
)

var rootDir = "./U"

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func readMP3File(path string, dirEntry os.DirEntry) (*os.File, error) {
	fileInfo, err := dirEntry.Info()
	check(err)

	if fileInfo.IsDir() {
		return nil, fmt.Errorf("dirEntry is a directory")
	}

	isMP3 := strings.HasSuffix(fileInfo.Name(), ".mp3")
	if !isMP3 {
		return nil, fmt.Errorf("the file is not an mp3 file")
	}

	return os.Open(filepath.Join(path, fileInfo.Name()))
}

func findNextFrame(file []byte, start, end int) int {
	end = min(end, len(file) - 4)

    for i := start; i <= end; i++ {
		if _, ok := id3.SupportedTags[string(file[i:i+4])]; ok {
			return i
		}
    }
    return end
}

func createHeader(file *os.File) id3.ID3Header {
	bHeader := make([]byte, 10)
	_, err := file.Read(bHeader)
	check(err)

	header, err := id3.ParseHeader(bHeader)
	check(err)
	fmt.Println(header.String())
	
	if header.Flags.ExtendedHeader {
		panic("extended header is not yet implemented")
	}

	return *header
}

func createTags(file *os.File, header id3.ID3Header) []id3.BaseTag {
	baseTags := make([]id3.BaseTag, 0)
	bTags := make([]byte, header.Size)
	n, err := file.Read(bTags)
	check(err)
	fmt.Printf("Number of bytes read: %d\n", n)

	end := len(bTags)

	for pos := 10; pos+10 <= end; {
		frame, err := id3.ParseTagFrame(bTags[pos:pos+10])
		if err != nil {
			pos = findNextFrame(bTags, pos+1, end)
			continue
		}

		ctor, supported := id3.SupportedTags[frame.FrameID]
		if !supported || frame.Size > uint32(end-pos-10) {
			fmt.Printf("Unsupported frame: %s\n", frame.FrameID)
			pos = findNextFrame(bTags, pos+1, end)
			continue
		}

		posAndHeader := pos + 10
		nextPos := findNextFrame(bTags, posAndHeader, end)
		actualSize := nextPos - posAndHeader

		content := bTags[posAndHeader : posAndHeader+actualSize]
		pos = nextPos

		tag := ctor(frame, content)
		baseTags = append(baseTags, tag)
	}

	return baseTags
}

func main() {
	dir, err := os.ReadDir(rootDir)
	check(err)

	for _, dirEntry := range dir {
		file, err := readMP3File(rootDir, dirEntry)
		if err != nil {
			fmt.Println(err)
			continue
		}

		defer file.Close()

		header := createHeader(file)

		tags := createTags(file, header)

		for i, v := range tags {
			fmt.Printf("index %d: %s\n", i, v)
		}
	}
}

