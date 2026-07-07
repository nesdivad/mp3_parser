package itunes

import (
	"bytes"
	"fmt"
	"strconv"
	"text/tabwriter"
)

type Track struct {
	TrackID       int    `xml:"Track ID"`
	Name          string `xml:"Name"`
	Artist        string `xml:"Artist"`
	Album         string `xml:"Album"`
	Grouping      string `xml:"Grouping"`
	Work          string `xml:"Work"`
	Genre         string `xml:"Genre"`
	Kind          string `xml:"Kind"`
	Size          int64  `xml:"Size"`
	TotalTime     int    `xml:"Total Time"`
	TrackNumber   int    `xml:"Track Number"`
	Year          int    `xml:"Year"`
	BPM           int    `xml:"BPM"`
	DateModified  string `xml:"Date Modified"`
	DateAdded     string `xml:"Date Added"`
	BitRate       int    `xml:"Bit Rate"`
	SampleRate    int    `xml:"Sample Rate"`
	PlayCount     int    `xml:"Play Count"`
	PlayDate      int64  `xml:"Play Date"`
	PlayDateUTC   string `xml:"Play Date UTC"`
	SkipCount     int    `xml:"Skip Count"`
	SkipDate      string `xml:"Skip Date"`
	ReleaseDate   string `xml:"Release Date"`
	Normalization int    `xml:"Normalization"`
	PersistentID  string `xml:"Persistent ID"`
	TrackType     string `xml:"Track Type"`
	Location      string `xml:"Location"`
}

func CreateTrack(d *Dict) (Track, error) {
	var t Track

	for _, pair := range d.Pairs {
		switch pair.Key {
		case "Track ID":
			t.TrackID, _ = strconv.Atoi(pair.Value.Text)
		case "Name":
			t.Name = pair.Value.Text
		case "Artist":
			t.Artist = pair.Value.Text
		case "Album":
			t.Album = pair.Value.Text
		case "Grouping":
			t.Grouping = pair.Value.Text
		case "Work":
			t.Work = pair.Value.Text
		case "Genre":
			t.Genre = pair.Value.Text
		case "Kind":
			t.Kind = pair.Value.Text
		case "Size":
			t.Size, _ = strconv.ParseInt(pair.Value.Text, 10, 64)
		case "Total Time":
			t.TotalTime, _ = strconv.Atoi(pair.Value.Text)
		case "Track Number":
			t.TrackNumber, _ = strconv.Atoi(pair.Value.Text)
		case "Year":
			t.Year, _ = strconv.Atoi(pair.Value.Text)
		case "BPM":
			t.BPM, _ = strconv.Atoi(pair.Value.Text)
		case "Date Modified":
			t.DateModified = pair.Value.Text
		case "Date Added":
			t.DateAdded = pair.Value.Text
		case "Bit Rate":
			t.BitRate, _ = strconv.Atoi(pair.Value.Text)
		case "Sample Rate":
			t.SampleRate, _ = strconv.Atoi(pair.Value.Text)
		case "Play Count":
			t.PlayCount, _ = strconv.Atoi(pair.Value.Text)
		case "Play Date":
			t.PlayDate, _ = strconv.ParseInt(pair.Value.Text, 10, 64)
		case "Play Date UTC":
			t.PlayDateUTC = pair.Value.Text
		case "Skip Count":
			t.SkipCount, _ = strconv.Atoi(pair.Value.Text)
		case "Skip Date":
			t.SkipDate = pair.Value.Text
		case "Release Date":
			t.ReleaseDate = pair.Value.Text
		case "Normalization":
			t.Normalization, _ = strconv.Atoi(pair.Value.Text)
		case "Persistent ID":
			t.PersistentID = pair.Value.Text
		case "Track Type":
			t.TrackType = pair.Value.Text
		case "Location":
			t.Location = pair.Value.Text
		}
	}

	return t, nil
}

func (t Track) String() string {
	var buf bytes.Buffer
	// Oppretter en tabwriter: minste bredde=0, tab-størrelse=4, padding=2, pad-karakter=' '
	w := tabwriter.NewWriter(&buf, 0, 4, 2, ' ', 0)

	// Tittel og hovedinfo
	fmt.Fprintf(w, "🎵 TRACK INFO\t\n")
	fmt.Fprintf(w, "-------------\t\n")
	fmt.Fprintf(w, "ID:\t%d\n", t.TrackID)
	fmt.Fprintf(w, "Tittel:\t%s\n", t.Name)
	fmt.Fprintf(w, "Artist:\t%s\n", t.Artist)
	fmt.Fprintf(w, "Album:\t%s\n", t.Album)
	fmt.Fprintf(w, "Sjanger:\t%s\n", t.Genre)

	// Tekniske detaljer
	fmt.Fprintf(w, "\n🛠️ TEKNISK\t\n")
	fmt.Fprintf(w, "----------\t\n")
	fmt.Fprintf(w, "Format:\t%s\n", t.Kind)
	fmt.Fprintf(w, "BPM:\t%d\n", t.BPM)
	fmt.Fprintf(w, "Bitrate:\t%d kbps\n", t.BitRate)

	// Spillehistorikk
	fmt.Fprintf(w, "\n📊 STATISTIKK\t\n")
	fmt.Fprintf(w, "-------------\t\n")
	fmt.Fprintf(w, "Avspillinger:\t%d\n", t.PlayCount)
	fmt.Fprintf(w, "Sist spilt:\t%s\n", t.PlayDateUTC)
	fmt.Fprintf(w, "Hoppet over:\t%d ganger\n", t.SkipCount)

	// Filplassering
	fmt.Fprintf(w, "\n📂 FIL\t\n")
	fmt.Fprintf(w, "------\t\n")
	fmt.Fprintf(w, "Sti:\t%s\n", t.Location)

	// Flush tvinger tabwriter til å regne ut kolonnebreddene og skrive til bufferen
	w.Flush()

	return buf.String()
}
