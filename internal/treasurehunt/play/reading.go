package play

import (
	"strconv"
	"strings"

	"amadan.net/rastrillo/rastrillo/form"
	"amadan.net/rastrillo/rastrillo/op"

	"treasurehunt/internal/treasurehunt/core"
)

var errForbidden = op.Forbidden{Reason: "force claim needs an admin"}

func refusal(message string) error { return op.Conflict{Message: message} }

// newReading reads a device position: latitude and longitude, and the
// accuracy in meters when the device gave one.
func newReading(parsed *form.Parsed) (core.Reading, bool) {
	lat, latOK := decimal(parsed.String("latitude"))
	long, longOK := decimal(parsed.String("longitude"))
	if !latOK || !longOK {
		return core.Reading{}, false
	}
	reading := core.Reading{Lat: lat, Long: long}
	if accuracy, ok := decimal(parsed.String("accuracy")); ok {
		reading.Accuracy = &accuracy
	}
	return reading, true
}

func decimal(text string) (float64, bool) {
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	return value, err == nil
}
