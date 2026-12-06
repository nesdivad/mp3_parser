package itunes

import "fmt"

type KeyValuePair struct {
	Key   string
	Value ValueRaw
}

func (kvp KeyValuePair) String() string {
	return fmt.Sprintf("Key: %v | Value: %v\n", kvp.Key, kvp.Value)
}

type ValueRaw struct {
	Type string
	Text string
	Dict *Dict `xml:"dict"`
}

func (v ValueRaw) String() string {
	return fmt.Sprintf("Type: %v | Text: %v | Dict: %v\n", v.Type, v.Text, v.Dict)
}
