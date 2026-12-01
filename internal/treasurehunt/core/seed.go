package core

import (
	"encoding/json"
	"errors"

	"gorm.io/gorm"
)

// Seed is a set of hunts to load: hunts by name, locations by name and
// city, and clues naming their hunt and location.
type Seed struct {
	Hunts     []SeedHunt     `json:"hunts"`
	Locations []SeedLocation `json:"locations"`
	Clues     []SeedClue     `json:"clues"`
}

type SeedHunt struct {
	Name                 string     `json:"name"`
	Description          *string    `json:"description"`
	Status               HuntStatus `json:"status"`
	Difficulty           Difficulty `json:"difficulty"`
	HuntType             HuntType   `json:"hunt_type"`
	Language             string     `json:"language"`
	CompletionMessage    *string    `json:"completion_message"`
	EstimatedDurationMin *int64     `json:"estimated_duration_min"`
	TreasureLocation     *string    `json:"treasure_location"`
	TreasureAccessCode   *string    `json:"treasure_access_code"`
	TreasureHint         *string    `json:"treasure_hint"`
}

type SeedLocation struct {
	Name         string       `json:"name"`
	City         string       `json:"city"`
	Country      string       `json:"country"`
	Description  *string      `json:"description"`
	Reasoning    *string      `json:"reasoning"`
	Difficulty   Difficulty   `json:"difficulty"`
	UnlockRadius *int64       `json:"unlock_radius"`
	Verification Verification `json:"verification_state"`
	Lat          float64      `json:"lat"`
	Long         float64      `json:"long"`
}

type SeedClue struct {
	Hunt        string     `json:"hunt"`
	Location    string     `json:"location"`
	City        string     `json:"city"`
	Title       *string    `json:"title"`
	Riddle      *string    `json:"riddle"`
	Description *string    `json:"description"`
	Difficulty  Difficulty `json:"difficulty"`
	Hints       TextList   `json:"hints"`
	FunFact     *string    `json:"fun_fact"`
	Reasoning   *string    `json:"reasoning"`
}

// SeedCounts is how many rows a seed created or brought up to date.
type SeedCounts struct{ Hunts, Locations, Clues int }

// SeedHunts loads a seed in one transaction. It is idempotent: a hunt,
// location or clue already there is updated to match, never doubled.
func SeedHunts(database *gorm.DB, data []byte) (SeedCounts, error) {
	var seed Seed
	if err := json.Unmarshal(data, &seed); err != nil {
		return SeedCounts{}, err
	}
	var counts SeedCounts
	err := database.Transaction(func(tx *gorm.DB) error {
		hunts, err := seedHunts(tx, seed.Hunts)
		if err != nil {
			return err
		}
		locations, err := seedLocations(tx, seed.Locations)
		if err != nil {
			return err
		}
		counts = SeedCounts{len(hunts), len(locations), len(seed.Clues)}
		return seedClues(tx, seed.Clues, hunts, locations)
	})
	return counts, err
}

func seedHunts(tx *gorm.DB, seeds []SeedHunt) (map[string]int64, error) {
	ids := map[string]int64{}
	for _, seed := range seeds {
		hunt := Hunt{Name: seed.Name, Status: seed.Status,
			Difficulty: seed.Difficulty, HuntType: seed.HuntType,
			Language: seed.Language, Description: text(seed.Description),
			CompletionMessage:    text(seed.CompletionMessage),
			EstimatedDurationMin: seed.EstimatedDurationMin,
			TreasureLocation:     text(seed.TreasureLocation),
			TreasureAccessCode:   text(seed.TreasureAccessCode),
			TreasureHint:         text(seed.TreasureHint), Tags: TextList{}}
		id, err := upsert(tx, &hunt, &hunt.ID, "name = ?", seed.Name)
		if err != nil {
			return nil, err
		}
		ids[seed.Name] = id
	}
	return ids, nil
}

func seedLocations(
	tx *gorm.DB, seeds []SeedLocation,
) (map[string]int64, error) {
	ids := map[string]int64{}
	for _, seed := range seeds {
		location := Location{Name: seed.Name, City: seed.City,
			Country: seed.Country, Description: text(seed.Description),
			Reasoning: text(seed.Reasoning), Difficulty: seed.Difficulty,
			UnlockRadius: seed.UnlockRadius, Lat: seed.Lat, Long: seed.Long,
			VerificationState: seed.Verification, ConfidenceScore: 0.5,
			Tags: TextList{}}
		id, err := upsert(tx, &location, &location.ID,
			"name = ? AND city = ?", seed.Name, seed.City)
		if err != nil {
			return nil, err
		}
		ids[seed.Name+"\x00"+seed.City] = id
	}
	return ids, nil
}

func seedClues(
	tx *gorm.DB, seeds []SeedClue, hunts, locations map[string]int64,
) error {
	for _, seed := range seeds {
		huntID, location := hunts[seed.Hunt],
			locations[seed.Location+"\x00"+seed.City]
		if huntID == 0 || location == 0 {
			return errors.New("seed: clue " + seed.Location +
				" names a hunt or location the seed does not have")
		}
		clue := Clue{HuntID: huntID, LocationID: location,
			Title: text(seed.Title), Riddle: text(seed.Riddle),
			Description: text(seed.Description), Difficulty: seed.Difficulty,
			Hints: seed.Hints, FunFact: text(seed.FunFact),
			Reasoning: text(seed.Reasoning)}
		_, err := upsert(tx, &clue, &clue.ID,
			"hunt_id = ? AND location_id = ?", huntID, location)
		if err != nil {
			return err
		}
	}
	return nil
}

// upsert updates the row the condition finds to match row, or creates
// it, and returns its id.
func upsert(
	tx *gorm.DB, row any, id *int64, condition string, values ...any,
) (int64, error) {
	var existing int64
	err := tx.Model(row).Where(condition, values...).Limit(1).
		Pluck("id", &existing).Error
	if err != nil {
		return 0, err
	}
	if existing == 0 {
		return *id, tx.Create(row).Error
	}
	*id = existing
	return existing, tx.Model(row).Select("*").Omit("id", "created_at").
		Updates(row).Error
}

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
