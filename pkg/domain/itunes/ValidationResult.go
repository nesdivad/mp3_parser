package itunes

import (
	"net/url"
	"os"
)

type ValidationResult struct {
	Count        int               `json:"count"`
	SuccessCount int               `json:"successCount"`
	FailedCount  int               `json:"failedCount"`
	Failures     map[string]string `json:"failures"`
}

func (v *ValidationResult) writeFailure(key string, value string) {
	if v.Failures == nil {
		v.Failures = make(map[string]string)
	}

	v.Failures[key] = value
}

func ValidateTracks(tracks []Track) ValidationResult {
	validationResult := ValidationResult{
		Count:        len(tracks),
		SuccessCount: 0,
		FailedCount:  0,
		Failures:     map[string]string{},
	}

	for _, t := range tracks {
		if t.Location == "" {
			validationResult.writeFailure(t.Name, "missing file location")
			continue
		}

		url, err := url.Parse(t.Location)
		if err != nil {
			validationResult.writeFailure(t.Name, "file location not a valid url")
			continue
		}

		if url.Scheme != "file" {
			validationResult.writeFailure(t.Name, "url scheme is not of type 'file'")
			continue
		}

		if _, err := os.Stat(url.Path); err != nil {
			validationResult.writeFailure(t.Name, "unable to read file")
			continue
		}

		validationResult.SuccessCount++
	}

	validationResult.FailedCount = len(validationResult.Failures)
	return validationResult
}
