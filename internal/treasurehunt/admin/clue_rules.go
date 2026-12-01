package admin

import (
	"strconv"
	"strings"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/op"

	"treasurehunt/internal/treasurehunt/core"
)

// saveClue checks a clue form and creates the clue, or updates the one
// with id, writing only the form's columns.
func saveClue(tx *gorm.DB, id int64, input values) (core.Clue, error) {
	clue, err := readClue(tx, id, input)
	if err != nil {
		return clue, err
	}
	if id == 0 {
		return clue, tx.Create(&clue).Error
	}
	clue.ID = id
	result := tx.Model(&clue).Select("HuntID", "LocationID", "Difficulty",
		"Title", "Riddle", "Description", "Reasoning", "Hints", "FunFact").
		Updates(&clue)
	if result.Error == nil && result.RowsAffected == 0 {
		return clue, op.NotFound{}
	}
	return clue, result.Error
}

// readClue checks a clue form: a hunt and a location that exist, at
// most one clue per location in a hunt, as Rails validated.
func readClue(tx *gorm.DB, id int64, input values) (core.Clue, error) {
	found := problems{}
	huntID := exists(tx, found, &core.Hunt{}, input, "hunt_id", "Hunt")
	locationID := exists(tx, found, &core.Location{}, input,
		"location_id", "Location")
	if !core.Difficulty(input["difficulty"]).Valid() {
		found.add("difficulty", "Difficulty is not included in the list")
	}
	if huntID != 0 && locationID != 0 {
		var taken int64
		err := tx.Model(&core.Clue{}).Where(
			"hunt_id = ? AND location_id = ? AND id <> ?",
			huntID, locationID, id).Count(&taken).Error
		if err != nil {
			return core.Clue{}, err
		}
		if taken > 0 {
			found.add("location_id",
				"Hunt can only have one clue per location in a hunt")
		}
	}
	return core.Clue{HuntID: huntID, LocationID: locationID,
		Difficulty: core.Difficulty(input["difficulty"]),
		Title:      strings.TrimSpace(input["title"]),
		Riddle:     input["riddle"], Description: input["description"],
		Reasoning: input["reasoning"], Hints: lines(input["hints"]),
		FunFact: input["fun_fact"]}, found.err()
}

// exists reads a chosen row's id and checks the row is there.
func exists(
	tx *gorm.DB, found problems, model any, input values, field,
	label string,
) int64 {
	id, err := strconv.ParseInt(input[field], 10, 64)
	if err != nil {
		found.add(field, label+" must exist")
		return 0
	}
	var count int64
	if tx.Model(model).Where("id = ?", id).Count(&count); count == 0 {
		found.add(field, label+" must exist")
		return 0
	}
	return id
}

// clueValues fills the edit form from a clue.
func clueValues(clue core.Clue) values {
	return values{"hunt_id": strconv.FormatInt(clue.HuntID, 10),
		"location_id": strconv.FormatInt(clue.LocationID, 10),
		"difficulty":  string(clue.Difficulty), "title": clue.Title,
		"riddle": clue.Riddle, "description": clue.Description,
		"reasoning": clue.Reasoning, "hints": strings.Join(clue.Hints, "\n"),
		"fun_fact": clue.FunFact}
}
