package admin

import (
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/op"

	"treasurehunt/internal/treasurehunt/core"
)

// saveHunt checks a hunt form and creates the hunt, or updates the one
// with id, writing only the form's columns.
func saveHunt(tx *gorm.DB, id int64, input values) (core.Hunt, error) {
	hunt, err := readHunt(input)
	if err != nil {
		return hunt, err
	}
	if id == 0 {
		return hunt, tx.Create(&hunt).Error
	}
	hunt.ID = id
	result := tx.Model(&hunt).Select("Name", "Description", "Status",
		"Difficulty", "HuntType", "Language", "Tags",
		"EstimatedDurationMin", "CompletionMessage", "TreasureLocation",
		"TreasureAccessCode", "TreasureHint").Updates(&hunt)
	if result.Error == nil && result.RowsAffected == 0 {
		return hunt, op.NotFound{}
	}
	return hunt, result.Error
}

// readHunt checks a hunt form with Rails' rules and messages.
func readHunt(input values) (core.Hunt, error) {
	found := problems{}
	found.required(input, "name", "Name")
	found.required(input, "language", "Language")
	status := core.HuntStatus(input["status"])
	if !hasChoice(core.HuntStatusChoices, input["status"]) {
		found.add("status", "Status is not included in the list")
	}
	if !core.Difficulty(input["difficulty"]).Valid() {
		found.add("difficulty", "Difficulty is not included in the list")
	}
	if !hasChoice(core.HuntTypeChoices, input["hunt_type"]) {
		found.add("hunt_type", "Hunt type is not included in the list")
	}
	duration := found.whole(input, "estimated_duration_min",
		"Estimated duration")
	return core.Hunt{Name: strings.TrimSpace(input["name"]),
		Description: input["description"], Status: status,
		Difficulty: core.Difficulty(input["difficulty"]),
		HuntType:   core.HuntType(input["hunt_type"]),
		Language:   strings.TrimSpace(input["language"]),
		Tags:       list(input["tags"]), EstimatedDurationMin: duration,
		CompletionMessage:  input["completion_message"],
		TreasureLocation:   input["treasure_location"],
		TreasureAccessCode: input["treasure_access_code"],
		TreasureHint:       input["treasure_hint"]}, found.err()
}

func hasChoice(choices func(string) []core.Option, value string) bool {
	for _, choice := range choices(value) {
		if choice.Selected {
			return true
		}
	}
	return false
}

// huntValues fills the edit form from a hunt.
func huntValues(hunt core.Hunt) values {
	input := values{"name": hunt.Name, "description": hunt.Description,
		"status": string(hunt.Status), "difficulty": string(hunt.Difficulty),
		"hunt_type": string(hunt.HuntType), "language": hunt.Language,
		"tags":                 strings.Join(hunt.Tags, ", "),
		"completion_message":   hunt.CompletionMessage,
		"treasure_location":    hunt.TreasureLocation,
		"treasure_access_code": hunt.TreasureAccessCode,
		"treasure_hint":        hunt.TreasureHint}
	if hunt.EstimatedDurationMin != nil {
		input["estimated_duration_min"] =
			strconv.FormatInt(*hunt.EstimatedDurationMin, 10)
	}
	return input
}

// markTreasure records who claimed the treasure and when, or with an
// empty claimant, that it is available again.
func markTreasure(
	tx *gorm.DB, id int64, claimant string, now time.Time,
) error {
	update := map[string]any{"treasure_claimed_at": nil,
		"treasure_claimed_by": ""}
	if claimant != "" {
		update = map[string]any{"treasure_claimed_at": now,
			"treasure_claimed_by": claimant}
	}
	result := tx.Model(&core.Hunt{}).Where("id = ?", id).Updates(update)
	if result.Error == nil && result.RowsAffected == 0 {
		return op.NotFound{}
	}
	return result.Error
}
