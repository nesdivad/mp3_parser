package id3

type BaseTag interface {
	Tag() string
	Value() any
	String() string
}

var SupportedTags = map[string]func(TagFrame, []byte) BaseTag{
	// ===== Core Metadata (Vanligste) =====
	"TIT1": NewTextTag,   // Content group description
	"TIT2": NewTextTag,   // Title/songname/content description
	"TIT3": NewTextTag,   // Subtitle/Description refinement
	"TALB": NewTextTag,   // Album/Movie/Show title
	"TPE1": NewTextTag,   // Lead performer(s)/Soloist(s)
	"TPE2": NewTextTag,   // Band/orchestra/accompaniment
	"TPE3": NewTextTag,   // Conductor/performer refinement
	"TPE4": NewTextTag,   // Interpreted, remixed, or otherwise modified by
	"TCOM": NewTextTag,   // Composer
	"TCON": NewTextTag,   // Content type (Genre)
	"TYER": NewNumberTag, // Year
	"TRCK": NewNumberTag, // Track number/Position in set
	"TLEN": NewTextTag,   // Length
	"TCOP": NewTextTag,   // Copyright message
	"TENC": NewTextTag,   // Encoded by
	"TPUB": NewTextTag,   // Publisher
	"TSRC": NewTextTag,   // ISRC

	// ===== Tekst =====
	"COMM": NewTextTag, // Comments
	"USLT": NewTextTag, // Unsynchronized lyric/text transcription
	"SYLT": NewTextTag, // Synchronized lyric/text
	"TEXT": NewTextTag, // Lyricist/Text writer
	"TXXX": NewTextTag, // User defined text information frame

	// ===== Teknisk =====
	"TBPM": NewNumberTag, // BPM (beats per minute)
	"TKEY": NewTextTag,   // Initial key
	"TMED": NewTextTag,   // Media type
	"TDAT": NewTextTag,   // Date
	"TIME": NewTextTag,   // Time
	"TFLT": NewTextTag,   // File type
	"TSSE": NewTextTag,   // Software/Hardware and settings used for encoding
	"TSIZ": NewTextTag,   // Size
	"TDLY": NewTextTag,   // Playlist delay
	"TRDA": NewTextTag,   // Recording dates
	"TOAL": NewTextTag,   // Original album/movie/show title
	"TOFN": NewTextTag,   // Original filename
	"TOLY": NewTextTag,   // Original lyricist(s)/text writer(s)
	"TOPE": NewTextTag,   // Original artist(s)/performer(s)
	"TORY": NewTextTag,   // Original release year
	"TOWN": NewTextTag,   // File owner/licensee
	"TPOS": NewTextTag,   // Part of a set
	"TRSN": NewTextTag,   // Internet radio station name
	"TRSO": NewTextTag,   // Internet radio station owner
	"TLAN": NewTextTag,   // Language(s)
	"PCNT": NewNumberTag, // Play counter
	"POPM": NewTextTag,   // Popularimeter
	"MCDI": NewTextTag,   // Music CD identifier
	"UFID": NewTextTag,   // Unique file identifier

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
