package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	domain "mp3id3/pkg/Domain"
	id3 "mp3id3/pkg/ID3"
	"os"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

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
			log.Printf("Unsupported frame: %s\n", frame.FrameID)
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

func extractTagsFromMP3File(entry os.FileInfo, relativePath string) domain.Track {
	if entry.IsDir() {
		log.Fatalf("File is directory: %s\n", entry.Name())
	}

	file, err := readMP3File(relativePath, entry)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	header := createHeader(file)
	tags := createTags(file, header)
	return domain.NewTrack(tags)
}

var pathFlag string
var outputFlag string

func init() {
	flag.StringVar(&pathFlag, "path", "", "The root directory for which to start scanning for mp3-files")
	flag.StringVar(&outputFlag, "output", "", "Store the output in a file. Defaults to stdout")

	flag.Parse()
}

func validateFlags() {
	if pathFlag == "" {
		flag.Usage()
		os.Exit(1)
	}
}

func writeResult(result any) {
	b, err := json.MarshalIndent(result, "", "  ")
	if outputFlag == "" {
		check(err)

		_, err = fmt.Fprint(os.Stdout, string(b) + "\n")
		check(err)
	} else {
		err = os.WriteFile(outputFlag, b, 0644)
		log.Printf("Wrote to: %s", outputFlag)
		check(err)
	}
}

func main() {
	validateFlags()

	fileInfo, err := os.Stat(pathFlag)
	check(err)

	track := extractTagsFromMP3File(fileInfo, pathFlag)

	writeResult(track)
}
