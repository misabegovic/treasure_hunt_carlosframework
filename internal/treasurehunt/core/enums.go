package core

import (
	"slices"
	"strings"
)

// Difficulty is how hard a hunt, location or clue is, stored by name.
type Difficulty string

const (
	Easy        Difficulty = "easy"
	Moderate    Difficulty = "moderate"
	Medium      Difficulty = "medium"
	Challenging Difficulty = "challenging"
	Hard        Difficulty = "hard"
)

// Difficulties lists every difficulty in the order forms offer them.
var Difficulties = []Difficulty{Easy, Moderate, Medium, Challenging, Hard}

// HuntStatus says whether players can see a hunt: only approved ones.
type HuntStatus string

const (
	Draft    HuntStatus = "draft"
	Approved HuntStatus = "approved"
	Archived HuntStatus = "archived"
)

// HuntStatuses lists every status in the order forms offer them.
var HuntStatuses = []HuntStatus{Draft, Approved, Archived}

// HuntType says whether a hunt ends at a reward or is played for fun.
type HuntType string

const (
	ForFun HuntType = "for_fun"
	Reward HuntType = "reward"
)

// HuntTypes lists every type in the order forms offer them.
var HuntTypes = []HuntType{ForFun, Reward}

// AdventureStatus is where one player's run of a hunt stands.
type AdventureStatus string

const (
	InProgress AdventureStatus = "in_progress"
	Completed  AdventureStatus = "completed"
	Abandoned  AdventureStatus = "abandoned"
)

// Verification is how far a location's coordinates have been confirmed.
type Verification string

const (
	AIGenerated   Verification = "ai_generated"
	AutoVerified  Verification = "auto_verified"
	HumanVerified Verification = "human_verified"
)

// Humanize turns a stored name into a label, as Rails' humanize does:
// "in_progress" reads "In progress".
func Humanize(name string) string {
	words := strings.ReplaceAll(name, "_", " ")
	if words == "" {
		return ""
	}
	return strings.ToUpper(words[:1]) + words[1:]
}

func (difficulty Difficulty) Label() string {
	return Humanize(string(difficulty))
}

func (status HuntStatus) Label() string { return Humanize(string(status)) }

func (kind HuntType) Label() string { return Humanize(string(kind)) }

func (status AdventureStatus) Label() string {
	return Humanize(string(status))
}

// Valid reports whether the difficulty is one the app knows.
func (difficulty Difficulty) Valid() bool {
	return slices.Contains(Difficulties, difficulty)
}

// Option is one choice in a select, for the field-select partial.
type Option struct {
	Label, Value string
	Selected     bool
}

// Choices offers values as a select's options, the current one selected.
func Choices[T ~string](
	values []T, label func(T) string, current string,
) []Option {
	choices := make([]Option, len(values))
	for index, value := range values {
		choices[index] = Option{Label: label(value), Value: string(value),
			Selected: string(value) == current}
	}
	return choices
}

// DifficultyChoices, HuntStatusChoices and HuntTypeChoices are the
// selects' options for pages, the current value selected.
func DifficultyChoices(current string) []Option {
	return Choices(Difficulties, Difficulty.Label, current)
}

func HuntStatusChoices(current string) []Option {
	return Choices(HuntStatuses, HuntStatus.Label, current)
}

func HuntTypeChoices(current string) []Option {
	return Choices(HuntTypes, HuntType.Label, current)
}
