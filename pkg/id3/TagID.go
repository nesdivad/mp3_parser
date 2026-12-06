package id3

type BaseTag interface {
	Tag() string
}

type TagFactory func(ID3Header, TagFrame, []byte) BaseTag

var SupportedTags = map[string]TagFactory{
	// ===== Core Metadata (Vanligste) =====
	"TIT1": NewTextSliceFrame, // Content group description
	"TIT2": NewTextSliceFrame, // Title/songname/content description
	"TIT3": NewTextSliceFrame, // Subtitle/Description refinement
	"TALB": NewTextSliceFrame, // Album/Movie/Show title
	"TPE1": NewTextSliceFrame, // Lead performer(s)/Soloist(s)
	"TPE2": NewTextSliceFrame, // Band/orchestra/accompaniment
	"TPE3": NewTextSliceFrame, // Conductor/performer refinement
	"TPE4": NewTextSliceFrame, // Interpreted, remixed, or otherwise modified by
	"TCOM": NewTextSliceFrame, // Composer
	"TCON": NewTextSliceFrame, // Content type (Genre)
	"TYER": NewNumberFrame,    // Year
	"TRCK": NewTextSliceFrame, // Track number/Position in set
	"TLEN": NewTextSliceFrame, // Length
	"TCOP": NewTextSliceFrame, // Copyright message
	"TENC": NewTextSliceFrame, // Encoded by
	"TPUB": NewTextSliceFrame, // Publisher
	"TSRC": NewTextSliceFrame, // ISRC
	"TMOO": NewTextSliceFrame, // Mood

	// ===== Tekst =====
	"COMM": NewCommentsFrame,    // Comments
	"USLT": NewLyricsFrame,      // Unsynchronized lyric/text transcription
	"SYLT": NewSYLTFrame,        // Synchronized lyric/text
	"TEXT": NewTextSliceFrame,   // Lyricist/Text writer
	"TXXX": NewUserDefinedFrame, // User defined text information frame

	// ===== Teknisk =====
	"TBPM": NewTextSliceFrame,   // BPM (beats per minute)
	"TKEY": NewTextSliceFrame,   // Initial key
	"TMED": NewTextSliceFrame,   // Media type
	"TDAT": NewTextSliceFrame,   // Date
	"TIME": NewTextSliceFrame,   // Time
	"TFLT": NewTextSliceFrame,   // File type
	"TSSE": NewTextSliceFrame,   // Software/Hardware and settings used for encoding
	"TSIZ": NewTextSliceFrame,   // Size
	"TDLY": NewTextSliceFrame,   // Playlist delay
	"TRDA": NewTextSliceFrame,   // Recording dates
	"TOAL": NewTextSliceFrame,   // Original album/movie/show title
	"TOFN": NewTextSliceFrame,   // Original filename
	"TOLY": NewTextSliceFrame,   // Original lyricist(s)/text writer(s)
	"TOPE": NewTextSliceFrame,   // Original artist(s)/performer(s)
	"TORY": NewTextSliceFrame,   // Original release year
	"TOWN": NewTextSliceFrame,   // File owner/licensee
	"TPOS": NewTextSliceFrame,   // Part of a set
	"TRSN": NewTextSliceFrame,   // Internet radio station name
	"TRSO": NewTextSliceFrame,   // Internet radio station owner
	"TLAN": NewTextSliceFrame,   // Language(s)
	"PCNT": NewPlayCounterFrame, // Play counter
	"POPM": NewTextFrame,        // Popularimeter
	"MCDI": NewTextFrame,        // Music CD identifier
	"UFID": NewTextFrame,        // Unique file identifier

	// ===== Bilder =====
	"APIC": NewAPICFrame, // Attached picture
	"GEOB": NewTextFrame, // General encapsulated object

	// ===== URL =====
	"WCOM": NewTextFrame, // Commercial information
	"WCOP": NewTextFrame, // Copyright/Legal information
	"WOAF": NewTextFrame, // Official audio file webpage
	"WOAR": NewTextFrame, // Official artist/performer webpage
	"WOAS": NewTextFrame, // Official audio source webpage
	"WORS": NewTextFrame, // Official internet radio station homepage
	"WPAY": NewTextFrame, // Payment
	"WPUB": NewTextFrame, // Publishers official webpage
	"WXXX": NewTextFrame, // User defined URL link frame

	// ===== Andre =====
	"AENC": NewTextFrame, // Audio encryption
	"COMR": NewTextFrame, // Commercial frame
	"ENCR": NewTextFrame, // Encryption method registration
	"EQUA": NewTextFrame, // Equalization
	"ETCO": NewTextFrame, // Event timing codes
	"GRID": NewTextFrame, // Group identification registration
	"IPLS": NewTextFrame, // Involved people list
	"LINK": NewTextFrame, // Linked information
	"MLLT": NewTextFrame, // MPEG location lookup table
	"OWNE": NewOWNEFrame, // Ownership frame
	"PRIV": NewTextFrame, // Private frame
	"RBUF": NewTextFrame, // Recommended buffer size
	"RVAD": NewTextFrame, // Relative volume adjustment
	"RVRB": NewTextFrame, // Reverb
	"POSS": NewTextFrame, // Position synchronisation frame
	"USER": NewTextFrame, // Terms of use
	"SYTC": NewTextFrame, // Synchronized tempo codes
}
