# mp3_parser

A Go library and set of command line tools for reading ID3v2 tags from mp3 files and for working with an exported Apple Music (iTunes) library.

## Features

- Parses ID3v2.3 and ID3v2.4 tags without external tag libraries.
- Parses M4A atoms and iTunes metadata.
- Maps frames to a `domain.Track` with title, artist, album, cover art, lyrics (plain and synchronized), track/disc position, length, year, genre, purchase information and more.
- Recovers from corrupt or truncated frames by scanning ahead for the next known frame ID.
- Reads the `Library.xml` exported from Apple Music and checks that each track's file exists.

Not supported yet: ID3v2.2, ID3v1, and tags with an extended header.

## Requirements

- Go 1.26 or newer

## Build

```sh
make build
```

The binaries are written to `bin/`. Cross-compile by setting `GOOS` and `GOARCH`:

```sh
make build GOOS=linux GOARCH=amd64
```

To build a single command under a name of your choice:

```sh
make build-one CMD=parse-mp3 NAME=mp3info
```

## Commands

### mp3info (`cmd/parse-mp3`)

Parses the ID3 tag of a single mp3 file and prints the track as JSON.

```sh
bin/mp3info -path song.mp3
bin/mp3info -path song.mp3 -output track.json
```

| Flag      | Description                                  |
|-----------|----------------------------------------------|
| `-path`   | Path to the mp3 file (required)              |
| `-output` | Write the JSON to this file instead of stdout |

### m4ainfo (`cmd/parse-m4a`)

Parses iTunes metadata and audio properties from a single M4A file and prints the track as JSON.

```sh
bin/m4ainfo -path song.m4a
bin/m4ainfo -path song.m4a -output track.json
```

| Flag      | Description                                  |
|-----------|----------------------------------------------|
| `-path`   | Path to the M4A file (required)              |
| `-output` | Write the JSON to this file instead of stdout |

### parse-itunes

Reads an exported Apple Music `Library.xml`.

```sh
bin/parse-itunes -path Library.xml          # validate that every track's file exists
bin/parse-itunes -path Library.xml -write   # print all tracks as JSON
```

| Flag     | Description                                              |
|----------|----------------------------------------------------------|
| `-path`  | Path to `Library.xml` (required)                         |
| `-write` | Print the parsed tracks instead of the validation result |

Without `-write`, the output is a summary with `count`, `successCount`, `failedCount` and a `failures` map from track name to reason.

### export-music-library

macOS only. Exports the Apple Music library to the given path by driving the Music app with AppleScript.

```sh
bin/export-music-library ~/Music/Library.xml
```

The script clicks menu items by name and expects the Music app to use Norwegian menus (`Arkiv → Bibliotek → Eksporter bibliotek…`). The terminal needs Accessibility permission in System Settings to control System Events.

## Using the library

```go
import "github.com/nesdivad/mp3_parser/pkg/mp3"

track, err := mp3.ParseFile("song.mp3")
if err != nil {
	// mp3.ErrNotMP3, mp3.ErrExtendedHeaderUnsupported or an I/O error
}
fmt.Println(track.Title, track.Artist.LeadPerformer)
```

`mp3.Parse(r io.Reader)` does the same for any reader positioned at the start of an ID3 tag.

`track.AudioProperties.Length` is the length in milliseconds. It is read from the Xing/Info or VBRI header in the first MPEG frame. Without such a header it is estimated from the bitrate and the file size, with the ID3v2 and ID3v1 tags excluded. If `r` is not an `io.Seeker`, the estimate reads `r` to the end.

## Packages

| Package              | Contents                                                        |
|----------------------|-----------------------------------------------------------------|
| `pkg/mp3`            | Entry point: reads the header and frames and builds a `Track`   |
| `pkg/m4a`            | Reads M4A atoms and maps iTunes metadata to a `Track`           |
| `pkg/id3`            | Header, flags and frame parsers, text decoding for v3 and v4    |
| `pkg/domain`         | `Track`, `Album`, `Artist`, `Lyrics` and other domain types     |
| `pkg/domain/itunes`  | Types for the Apple Music plist and track validation            |
| `pkg/mp3log`         | Loggers that prefix messages with file, line and function       |

## Tests

```sh
go test ./...
```

## Docs

- [ID3v2.3.0](https://mutagen-specs.readthedocs.io/en/latest/id3/id3v2.3.0.html)
- [ID3v2.4.0](https://mutagen-specs.readthedocs.io/en/latest/id3/id3v2.4.0-frames.html)

### M4A

- [Atoms in Apple Quicktime file format](https://developer.apple.com/documentation/quicktime-file-format/atoms)
- [MP4RA atoms](https://mp4ra.org/registered-types/boxes)
- [Sample description atom](https://developer.apple.com/documentation/quicktime-file-format/sample_description_atom)
- [iTunes metadata](https://github.com/sergiomb2/libmp4v2/wiki/iTunesMetadata)
