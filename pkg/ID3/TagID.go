package id3

type BaseTag interface {
	Tag() string
	Value() any
	String() string
}

type TagFactory func(ID3Header, TagFrame, []byte) BaseTag

var SupportedTags = map[string]TagFactory{
	// ===== Core Metadata (Vanligste) =====
	"TIT1": NewTextSliceTag, // Content group description
	"TIT2": NewTextSliceTag, // Title/songname/content description
	"TIT3": NewTextSliceTag, // Subtitle/Description refinement
	"TALB": NewTextSliceTag, // Album/Movie/Show title
	"TPE1": NewTextSliceTag, // Lead performer(s)/Soloist(s)
	"TPE2": NewTextSliceTag, // Band/orchestra/accompaniment
	"TPE3": NewTextSliceTag, // Conductor/performer refinement
	"TPE4": NewTextSliceTag, // Interpreted, remixed, or otherwise modified by
	"TCOM": NewTextSliceTag, // Composer
	"TCON": NewTextSliceTag, // Content type (Genre)
	"TYER": NewNumberTag,    // Year
	"TRCK": NewTextSliceTag, // Track number/Position in set
	"TLEN": NewTextSliceTag, // Length
	"TCOP": NewTextSliceTag, // Copyright message
	"TENC": NewTextSliceTag, // Encoded by
	"TPUB": NewTextSliceTag, // Publisher
	"TSRC": NewTextSliceTag, // ISRC

	// ===== Tekst =====
	"COMM": NewTextTag,        // Comments
	"USLT": NewTextTag,        // Unsynchronized lyric/text transcription
	"SYLT": NewTextTag,        // Synchronized lyric/text
	"TEXT": NewTextSliceTag,   // Lyricist/Text writer
	"TXXX": NewUserDefinedTag, // User defined text information frame

	// ===== Teknisk =====
	"TBPM": NewTextSliceTag,   // BPM (beats per minute)
	"TKEY": NewTextSliceTag,   // Initial key
	"TMED": NewTextSliceTag,   // Media type
	"TDAT": NewTextSliceTag,   // Date
	"TIME": NewTextSliceTag,   // Time
	"TFLT": NewTextSliceTag,   // File type
	"TSSE": NewTextSliceTag,   // Software/Hardware and settings used for encoding
	"TSIZ": NewTextSliceTag,   // Size
	"TDLY": NewTextSliceTag,   // Playlist delay
	"TRDA": NewTextSliceTag,   // Recording dates
	"TOAL": NewTextSliceTag,   // Original album/movie/show title
	"TOFN": NewTextSliceTag,   // Original filename
	"TOLY": NewTextSliceTag,   // Original lyricist(s)/text writer(s)
	"TOPE": NewTextSliceTag,   // Original artist(s)/performer(s)
	"TORY": NewTextSliceTag,   // Original release year
	"TOWN": NewTextSliceTag,   // File owner/licensee
	"TPOS": NewTextSliceTag,   // Part of a set
	"TRSN": NewTextSliceTag,   // Internet radio station name
	"TRSO": NewTextSliceTag,   // Internet radio station owner
	"TLAN": NewTextSliceTag,   // Language(s)
	"PCNT": NewPlayCounterTag, // Play counter
	"POPM": NewTextTag,        // Popularimeter
	"MCDI": NewTextTag,        // Music CD identifier
	"UFID": NewTextTag,        // Unique file identifier

	// ===== Bilder =====
	"APIC": NewAPICTag, // Attached picture
	"GEOB": NewTextTag, // General encapsulated object

	// ===== URL =====
	"WCOM": NewTextTag, // Commercial information
	"WCOP": NewTextTag, // Copyright/Legal information
	"WOAF": NewTextTag, // Official audio file webpage
	"WOAR": NewTextTag, // Official artist/performer webpage
	"WOAS": NewTextTag, // Official audio source webpage
	"WORS": NewTextTag, // Official internet radio station homepage
	"WPAY": NewTextTag, // Payment
	"WPUB": NewTextTag, // Publishers official webpage
	"WXXX": NewTextTag, // User defined URL link frame

	// ===== Andre =====
	"AENC": NewTextTag, // Audio encryption
	"COMR": NewTextTag, // Commercial frame
	"ENCR": NewTextTag, // Encryption method registration
	"EQUA": NewTextTag, // Equalization
	"ETCO": NewTextTag, // Event timing codes
	"GRID": NewTextTag, // Group identification registration
	"IPLS": NewTextTag, // Involved people list
	"LINK": NewTextTag, // Linked information
	"MLLT": NewTextTag, // MPEG location lookup table
	"OWNE": NewTextTag, // Ownership frame
	"PRIV": NewTextTag, // Private frame
	"RBUF": NewTextTag, // Recommended buffer size
	"RVAD": NewTextTag, // Relative volume adjustment
	"RVRB": NewTextTag, // Reverb
	"POSS": NewTextTag, // Position synchronisation frame
	"USER": NewTextTag, // Terms of use
	"SYTC": NewTextTag, // Synchronized tempo codes
}
