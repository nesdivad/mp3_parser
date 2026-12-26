package domain

type AudioProperties struct {
	Length           int    `json:"length"`
	DataFormat       string `json:"dataFormat"`
	SampleSize       uint16 `json:"sampleSize"`
	SampleRate       uint32 `json:"sampleRate"`
	NumberOfChannels uint16 `json:"numberOfChannels"`
	Encoding         string `json:"encoding"`
	Codec            string `json:"codec"`
	Bitrate          uint32 `json:"bitrate"`
	MaxBitrate       uint32 `json:"maxBitrate"`
}
