package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/nesdivad/mp3_parser/pkg/mp3log"
)

var pathFlag string

var containers = map[string]bool{
	"moov": true,
	"trak": true,
	"mdia": true,
	"minf": true,
	"stbl": true,
	"udta": true,
	"meta": true,
	"ilst": true,
}

type AtomHeader struct {
	HeaderSize uint64
	Size       uint64
	Type       string
}

func (a AtomHeader) String() string {
	return fmt.Sprintf("Header size: %d, Size: %d, Type: %s", a.HeaderSize, a.Size, a.Type)
}

func main() {
	flag.StringVar(&pathFlag, "path", "", "path to .m4a-file")
	flag.Parse()

	if !strings.HasSuffix(pathFlag, ".m4a") {
		fmt.Fprintln(os.Stderr, "not .m4a file")
		os.Exit(1)
	}

	file, err := os.Open(pathFlag)

	if err != nil {
		fmt.Fprintln(os.Stderr, "unable to open file")
		os.Exit(1)
	}

	defer file.Close()

	err = readAtoms(file, 0)
	if err != nil {
		mp3log.LogError.Fatal(err)
	}
}

func readAtoms(file io.ReadSeeker, depth int) error {
	for {
		header, err := readAtomHeader(file)
		if err == io.EOF {
			return nil
		}

		mp3log.LogInfo.Println(header.String())

		if header.Size == 0 {
			return nil
		}

		contentSize := int64(header.Size - header.HeaderSize)

		if !containers[header.Type] {
			if _, err = file.Seek(contentSize, io.SeekCurrent); err != nil {
				mp3log.LogError.Fatal(err)
			}

			continue
		}

		bContent := make([]byte, contentSize)
		if _, err := io.ReadFull(file, bContent); err != nil {
			mp3log.LogError.Fatal(err)
		}

		if header.Type != "mdat" && header.Size < 256 {
			mp3log.LogInfo.Printf("%s, depth: %d", hex.Dump(bContent), depth)
		}

		if err = readAtoms(bytes.NewReader(bContent), depth+1); err != nil {
			mp3log.LogError.Fatal(err)
		}
	}
}

func readAtomHeader(r io.ReadSeeker) (AtomHeader, error) {
	var buf [8]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return AtomHeader{}, err
	}

	header := AtomHeader{
		Type:       string(buf[4:8]),
		Size:       uint64(binary.BigEndian.Uint32(buf[0:4])),
		HeaderSize: 8,
	}

	if header.Size == 1 {
		if _, err := io.ReadFull(r, buf[:]); err != nil {
			return AtomHeader{}, fmt.Errorf("lese utvidet størrelse for %q: %w", header.Type, err)
		}
		header.Size = binary.BigEndian.Uint64(buf[:])
		header.HeaderSize = 16
	}

	if header.Size != 0 && header.Size < header.HeaderSize {
		return AtomHeader{}, fmt.Errorf("ugyldig størrelse %d for atom %q", header.Size, header.Type)
	}

	return header, nil
}
