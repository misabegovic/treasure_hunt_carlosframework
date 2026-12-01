package core

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"slices"
)

// IDList is a JSON array of row ids in a text column, the way the Rails
// app kept solved clue ids on an adventure.
type IDList []int64

// TextList is a JSON array of strings in a text column: a clue's hints,
// an adventure's revealed hints, a hunt's or location's tags.
type TextList []string

func (IDList) GormDataType() string   { return "text" }
func (TextList) GormDataType() string { return "text" }

func (list IDList) Value() (driver.Value, error) {
	return encodeList(list)
}

func (list TextList) Value() (driver.Value, error) {
	return encodeList(list)
}

func (list *IDList) Scan(source any) error {
	return decodeList(source, (*[]int64)(list))
}

func (list *TextList) Scan(source any) error {
	return decodeList(source, (*[]string)(list))
}

// Has reports whether the list holds id.
func (list IDList) Has(id int64) bool {
	return slices.Contains(list, id)
}

// Has reports whether the list holds text.
func (list TextList) Has(text string) bool {
	return slices.Contains(list, text)
}

func encodeList[T any](list []T) (driver.Value, error) {
	if list == nil {
		return "[]", nil
	}
	encoded, err := json.Marshal(list)
	return string(encoded), err
}

func decodeList[T any](source any, list *[]T) error {
	var raw []byte
	switch value := source.(type) {
	case nil:
		*list = nil
		return nil
	case string:
		raw = []byte(value)
	case []byte:
		raw = value
	default:
		return fmt.Errorf("a JSON list column holds %T, not text", source)
	}
	if len(raw) == 0 {
		*list = nil
		return nil
	}
	return json.Unmarshal(raw, list)
}
