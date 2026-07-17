package domain

import "fmt"

type Artist struct {
	LeadPerformer string `json:"leadPerformer"`
	Band          string `json:"band"`
}

func (artist Artist) String() string {
	return fmt.Sprintf("Lead performer=%s,Band=%s", artist.LeadPerformer, artist.Band)
}
