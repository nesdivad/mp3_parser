package domain

import "fmt"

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

func (properties AudioProperties) String() string {
	return fmt.Sprintf("Length=%d,DataFormat=%s,SampleSize=%d,SampleRate=%d,NumberOfChannels=%d,Encoding=%s,Codec=%s,Bitrate=%d,MaxBitrate=%d",
		properties.Length,
		properties.DataFormat,
		properties.SampleSize,
		properties.SampleRate,
		properties.NumberOfChannels,
		properties.Encoding,
		properties.Codec,
		properties.Bitrate,
		properties.MaxBitrate)
}
