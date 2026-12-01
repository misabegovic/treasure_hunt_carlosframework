package admin

import (
	"strconv"
	"strings"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/op"

	"treasurehunt/internal/treasurehunt/core"
)

// standingsTopic is the leaderboard's live topic: deleting a hunt or
// its places changes the standings.
const standingsTopic = "leaderboard"

// saveLocation checks a location form and creates the location, or
// updates the one with id, writing only the form's columns.
func saveLocation(
	tx *gorm.DB, id int64, input values,
) (core.Location, error) {
	location, err := readLocation(input)
	if err != nil {
		return location, err
	}
	if id == 0 {
		location.ConfidenceScore = 0.5
		location.VerificationState = core.AIGenerated
		return location, tx.Create(&location).Error
	}
	location.ID = id
	result := tx.Model(&location).Select("Name", "Lat", "Long", "Country",
		"City", "Difficulty", "UnlockRadius", "Description", "Reasoning",
		"Tags").Updates(&location)
	if result.Error == nil && result.RowsAffected == 0 {
		return location, op.NotFound{}
	}
	return location, result.Error
}

// readLocation checks a location form with Rails' rules and messages.
func readLocation(input values) (core.Location, error) {
	found := problems{}
	for field, label := range map[string]string{"name": "Name",
		"country": "Country", "city": "City", "lat": "Lat",
		"long": "Long"} {
		found.required(input, field, label)
	}
	lat, _ := found.decimal(input, "lat", "Lat")
	long, _ := found.decimal(input, "long", "Long")
	if lat < -90 || lat > 90 {
		found.add("lat", "Lat must be between -90 and 90")
	}
	if long < -180 || long > 180 {
		found.add("long", "Long must be between -180 and 180")
	}
	radius := found.whole(input, "unlock_radius", "Unlock radius")
	if radius != nil && *radius <= 0 {
		found.add("unlock_radius", "Unlock radius must be greater than 0")
	}
	difficulty := core.Difficulty(input["difficulty"])
	if !difficulty.Valid() {
		found.add("difficulty", "Difficulty is not included in the list")
	}
	return core.Location{Name: strings.TrimSpace(input["name"]),
			Lat: lat, Long: long, Country: strings.TrimSpace(input["country"]),
			City: strings.TrimSpace(input["city"]), Difficulty: difficulty,
			UnlockRadius: radius, Description: input["description"],
			Reasoning: input["reasoning"], Tags: list(input["tags"])},
		found.err()
}

// locationValues fills the edit form from a location.
func locationValues(location core.Location) values {
	input := values{"name": location.Name, "country": location.Country,
		"city": location.City, "difficulty": string(location.Difficulty),
		"description": location.Description, "reasoning": location.Reasoning,
		"tags": strings.Join(location.Tags, ", "),
		"lat":  strconv.FormatFloat(location.Lat, 'f', -1, 64),
		"long": strconv.FormatFloat(location.Long, 'f', -1, 64)}
	if location.UnlockRadius != nil {
		input["unlock_radius"] = strconv.FormatInt(*location.UnlockRadius, 10)
	}
	return input
}

// deleteRow deletes one row; the foreign keys take what hangs off it.
func deleteRow(tx *gorm.DB, row any, id int64) error {
	result := tx.Delete(row, id)
	if result.Error == nil && result.RowsAffected == 0 {
		return op.NotFound{}
	}
	return result.Error
}

// deletion is the data the shared delete confirmation draws.
func deletion(kind, name, back, action, consequence string) map[string]any {
	return map[string]any{"Section": "admin", "Kind": kind, "Name": name,
		"Back": back, "Action": action, "Consequence": consequence}
}
