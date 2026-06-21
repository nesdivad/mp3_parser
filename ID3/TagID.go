package id3

type BaseTag interface {
	Tag() string
	Value() any
	String() string
}

var SupportedTags = map[string]func(TagFrame, []byte)BaseTag{
    "TIT2": NewTextTag,  // Tittel
    "TPE1": NewTextTag,  // Artist
    "TPE2": NewTextTag,  // Band/akkompagnement
    "TALB": NewTextTag,  // Album
    "TYER": NewTextTag,  // År
    "TRCK": NewTextTag,  // Spornummer
    "TCON": NewTextTag,  // Sjanger
    "TCOM": NewTextTag,  // Komponist

    // Tekst
    "COMM": NewTextTag,  // Kommentar
    "USLT": NewTextTag,  // Usynkronisert tekst (lyrics)
    "SYLT": NewTextTag,  // Synkronisert tekst

    // Bilder
    "APIC": NewAPICTag,  // Vedlegg bilde

    // Teknisk
    // "TSRC": true,  // ISRC
    // "TLEN": true,  // Lengde (ms)
    // "TBPM": true,  // BPM

    // Ekstra
    "TXXX": NewTextTag,  // Brukerdefinert tekst
    "WXXX": NewTextTag,  // Brukerdefinert URL
	// Apple/iTunes-spesifikke tags
	"TCMP": NewTextTag,  // Samling (Compilation flag)
	"TIT3": NewTextTag,  // Subtitle/Description
	"TPE4": NewTextTag,  // Remixer
	// - ITUNNORM (normaliseringsdata)
	// - iTunPGAP (gapless playback)
	// - iTunSMPB (sound check)
	// - com.apple.iTunes:GROUPING
	// - com.apple.iTunes:WORK
	// - com.apple.iTunes:MOVEMENT
	// Sort order
	// "TSOP": true,  // Artist sort order
	// "TSOA": true,  // Album sort order
	// "TSOT": true,  // Title sort order
	// "TSO2": true,  // Album artist sort order
	// "TSOC": true,  // Composer sort order
	// Teknisk
	// "MCDI": true,  // Music CD Identifier
}
