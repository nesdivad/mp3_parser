package id3

type PictureType byte

const (
    PictureTypeOther PictureType = iota
    PictureTypeFileIconPNG
    PictureTypeOtherFileIcon
    PictureTypeCoverFront
    PictureTypeCoverBack
    PictureTypeLeafletPage
    PictureTypeMedia
    PictureTypeLeadArtist
    PictureTypeArtist
    PictureTypeConductor
    PictureTypeBand
    PictureTypeComposer
    PictureTypeLyricist
    PictureTypeRecordingLocation
    PictureTypeDuringRecording
    PictureTypeDuringPerformance
    PictureTypeMovieCapture
    PictureTypeBrightColouredFish
    PictureTypeIllustration
    PictureTypeBandLogo
    PictureTypePublisherLogo
)

func (pt PictureType) String() string {
    switch pt {
    case PictureTypeOther:
        return "Other"
    case PictureTypeFileIconPNG:
        return "32x32 pixels 'file icon' (PNG only)"
    case PictureTypeOtherFileIcon:
        return "Other file icon"
    case PictureTypeCoverFront:
        return "Cover (front)"
    case PictureTypeCoverBack:
        return "Cover (back)"
    case PictureTypeLeafletPage:
        return "Leaflet page"
    case PictureTypeMedia:
        return "Media (e.g. label side of CD)"
    case PictureTypeLeadArtist:
        return "Lead artist/lead performer/soloist"
    case PictureTypeArtist:
        return "Artist/performer"
    case PictureTypeConductor:
        return "Conductor"
    case PictureTypeBand:
        return "Band/Orchestra"
    case PictureTypeComposer:
        return "Composer"
    case PictureTypeLyricist:
        return "Lyricist/text writer"
    case PictureTypeRecordingLocation:
        return "Recording Location"
    case PictureTypeDuringRecording:
        return "During recording"
    case PictureTypeDuringPerformance:
        return "During performance"
    case PictureTypeMovieCapture:
        return "Movie/video screen capture"
    case PictureTypeBrightColouredFish:
        return "A bright coloured fish"
    case PictureTypeIllustration:
        return "Illustration"
    case PictureTypeBandLogo:
        return "Band/artist logotype"
    case PictureTypePublisherLogo:
        return "Publisher/Studio logotype"
    default:
        return "Unknown"
    }
}
