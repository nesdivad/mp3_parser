package main

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"io"
	domain "mp3id3/Domain"
	"mp3id3/Domain/itunes"
	id3 "mp3id3/ID3"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var rootDir = "/Users/kristoffer/Music/iTunes/iTunes Media/Music/Arooj Aftab"

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// Reads the file from the path and checks if it's an mp3-file
func readMP3File(path string, fileInfo os.FileInfo) (*os.File, error) {
	isMP3 := strings.HasSuffix(fileInfo.Name(), ".mp3")
	if !isMP3 {
		return nil, fmt.Errorf("the file is not an mp3 file")
	}

	return os.Open(path)
}

func findNextFrame(file []byte, start, end int) int {
	end = min(end, len(file)-4)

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

	if header.Flags.ExtendedHeader {
		panic("extended header is not yet implemented")
	}

	return *header
}

func createTags(file *os.File, header id3.ID3Header) []id3.BaseTag {
	baseTags := make([]id3.BaseTag, 0)
	bTags := make([]byte, header.Size)
	_, err := file.Read(bTags)
	check(err)

	end := len(bTags)

	for pos := 0; pos+10 <= end; {
		frame, err := id3.ParseTagFrame(bTags[pos : pos+10])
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

		tag := ctor(header, frame, content)
		baseTags = append(baseTags, tag)
	}

	return baseTags
}

func extractTagsFromMP3Files(entries []os.DirEntry, relativePath string) []domain.Track {
	var tracks = make([]domain.Track, 0)
	for _, dirEntry := range entries {
		fileInfo, err := dirEntry.Info()
		check(err)

		path := filepath.Join(relativePath, fileInfo.Name())

		if fileInfo.IsDir() {
			dirEntries, err := os.ReadDir(path)
			check(err)
			fmt.Printf("File is directory: %s\n", fileInfo.Name())

			tracks = append(tracks, extractTagsFromMP3Files(dirEntries, path)...)
		} else {
			file, err := readMP3File(path, fileInfo)
			if err != nil {
				fmt.Println(err)
				continue
			}

			defer file.Close()

			header := createHeader(file)
			tags := createTags(file, header)
			tracks = append(tracks, domain.NewTrack(tags))
		}
	}

	return tracks
}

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
