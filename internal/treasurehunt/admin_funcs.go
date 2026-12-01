package treasurehunt

import (
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"unicode/utf8"

	"treasurehunt/internal/treasurehunt/core"
)

// adminFuncs are the admin pages' wordings of a record's values.
var adminFuncs = template.FuncMap{
	"upper": strings.ToUpper, "truncate": truncate, "radius": radius,
	"radiusLong": radiusLong, "tagList": tagList, "minutes": minutes,
	"mapsURL": mapsURL, "statusTone": statusTone, "huntQuery": huntQuery,
	"treasureStatus": treasureStatus, "huntChoices": huntChoices,
	"locationChoices": locationChoices,
}

// truncate shortens text to length characters, as Rails' truncate did.
func truncate(text string, length int) string {
	if utf8.RuneCountInString(text) <= length {
		return text
	}
	runes := []rune(text)
	return string(runes[:length-3]) + "..."
}

func radius(meters *int64) string {
	if meters == nil {
		return "-"
	}
	return fmt.Sprintf("%dm", *meters)
}

func radiusLong(meters *int64) string {
	if meters == nil {
		return "Not set"
	}
	return fmt.Sprintf("%d meters", *meters)
}

func tagList(tags core.TextList) string {
	if len(tags) == 0 {
		return "No tags"
	}
	return strings.Join(tags, ", ")
}

func minutes(value *int64) string {
	if value == nil {
		return "Not set"
	}
	return fmt.Sprintf("%d minutes", *value)
}

// mapsURL links coordinates to Google Maps, as the Rails admin did.
func mapsURL(lat, long float64) template.URL {
	return template.URL(fmt.Sprintf("https://www.google.com/maps?q=%s,%s",
		strconv.FormatFloat(lat, 'f', -1, 64),
		strconv.FormatFloat(long, 'f', -1, 64)))
}

// statusTone colours a hunt's status pill; its label says the status.
func statusTone(status core.HuntStatus) string {
	return map[core.HuntStatus]string{core.Draft: "warning",
		core.Approved: "positive", core.Archived: "neutral"}[status]
}

func huntQuery(huntID string) string {
	if huntID == "" {
		return ""
	}
	return "?hunt_id=" + huntID
}

func treasureStatus(hunt core.Hunt) string {
	if hunt.TreasureClaimedAt == nil {
		return "Available"
	}
	return fmt.Sprintf("Claimed by %s at %s", hunt.TreasureClaimedBy,
		hunt.TreasureClaimedAt.Format("Jan 02, 15:04"))
}

// huntChoices and locationChoices offer rows by name for the clue form.
func huntChoices(hunts []core.Hunt, current string) []core.Option {
	choices := []core.Option{{Label: "Select a hunt", Value: ""}}
	for _, hunt := range hunts {
		value := strconv.FormatInt(hunt.ID, 10)
		choices = append(choices, core.Option{Label: hunt.Name,
			Value: value, Selected: value == current})
	}
	return choices
}

func locationChoices(
	locations []core.Location, current string,
) []core.Option {
	choices := []core.Option{{Label: "Select a location", Value: ""}}
	for _, location := range locations {
		value := strconv.FormatInt(location.ID, 10)
		choices = append(choices, core.Option{Label: location.Name,
			Value: value, Selected: value == current})
	}
	return choices
}
