//rastrillo:data the schema, one column a line: a GORM tag cannot wrap

package core

import "time"

// User is an attendee or an admin. Admins create every account; there
// is no sign-up.
type User struct {
	ID           int64
	Email        string `gorm:"not null;uniqueIndex"`
	FirstName    string `gorm:"not null;default:''"`
	LastName     string `gorm:"not null;default:''"`
	PasswordHash string `gorm:"not null"`
	Admin        bool   `gorm:"not null;default:false"`
	FlaggedAt    *time.Time
	FlagReason   string `gorm:"not null;default:''"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Location is a real place with coordinates and an unlock radius.
type Location struct {
	ID                int64
	Name              string     `gorm:"not null"`
	City              string     `gorm:"not null;index"`
	Country           string     `gorm:"not null;index"`
	Lat               float64    `gorm:"not null;index:idx_locations_lat_long"`
	Long              float64    `gorm:"not null;index:idx_locations_lat_long"`
	Description       string     `gorm:"not null;default:''"`
	Reasoning         string     `gorm:"not null;default:''"`
	Difficulty        Difficulty `gorm:"not null;default:easy"`
	UnlockRadius      *int64
	AvgPlayerLat      *float64
	AvgPlayerLng      *float64
	ConfidenceScore   float64      `gorm:"not null;default:0.5"`
	UsageCount        int64        `gorm:"not null;default:0"`
	VerificationState Verification `gorm:"not null;default:ai_generated"`
	Tags              TextList     `gorm:"not null;default:'[]'"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// Hunt is a route of clues. Only approved hunts with clues are played.
type Hunt struct {
	ID                   int64
	Name                 string     `gorm:"not null"`
	Description          string     `gorm:"not null;default:''"`
	Status               HuntStatus `gorm:"not null;default:draft;index"`
	Difficulty           Difficulty `gorm:"not null;default:easy"`
	HuntType             HuntType   `gorm:"not null;default:for_fun"`
	Language             string     `gorm:"not null;default:en"`
	EstimatedDurationMin *int64
	CompletionMessage    string `gorm:"not null;default:''"`
	TreasureLocation     string `gorm:"not null;default:''"`
	TreasureAccessCode   string `gorm:"not null;default:''"`
	TreasureHint         string `gorm:"not null;default:''"`
	TreasureImageKey     string `gorm:"not null;default:''"`
	TreasureImageType    string `gorm:"not null;default:''"`
	TreasureClaimedAt    *time.Time
	TreasureClaimedBy    string   `gorm:"not null;default:''"`
	Tags                 TextList `gorm:"not null;default:'[]'"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// Clue links a hunt to a location with a riddle, hints and a fun fact.
// Players meet a hunt's clues in id order.
type Clue struct {
	ID          int64
	HuntID      int64      `gorm:"not null;index;uniqueIndex:idx_clues_hunt_location"`
	Hunt        *Hunt      `gorm:"constraint:OnDelete:CASCADE"`
	LocationID  int64      `gorm:"not null;index;uniqueIndex:idx_clues_hunt_location"`
	Location    *Location  `gorm:"constraint:OnDelete:CASCADE"`
	Title       string     `gorm:"not null;default:''"`
	Riddle      string     `gorm:"not null;default:''"`
	Description string     `gorm:"not null;default:''"`
	Difficulty  Difficulty `gorm:"not null;default:easy"`
	Hints       TextList   `gorm:"not null;default:'[]'"`
	FunFact     string     `gorm:"not null;default:''"`
	Reasoning   string     `gorm:"not null;default:''"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Adventure is one player's run of a hunt.
type Adventure struct {
	ID                  int64
	UserID              int64           `gorm:"not null;index;uniqueIndex:idx_adventures_one_in_progress,where:status = 'in_progress'"`
	User                *User           `gorm:"constraint:OnDelete:CASCADE"`
	HuntID              int64           `gorm:"not null;index;uniqueIndex:idx_adventures_one_in_progress"`
	Hunt                *Hunt           `gorm:"constraint:OnDelete:CASCADE"`
	Status              AdventureStatus `gorm:"not null;default:in_progress;index"`
	CurrentClueID       *int64          `gorm:"index"`
	CurrentClue         *Clue           `gorm:"constraint:OnDelete:SET NULL"`
	SolvedClueIDs       IDList          `gorm:"column:solved_clue_ids;not null;default:'[]'"`
	RevealedHints       TextList        `gorm:"not null;default:'[]'"`
	HintsUsed           int64           `gorm:"not null;default:0"`
	LastHintRevealedAt  *time.Time
	ClaimToken          string `gorm:"not null;default:''"`
	ClaimTokenExpiresAt *time.Time
	LastCheckAt         *time.Time
	LastCheckLat        *float64
	LastCheckLong       *float64
	LastCheckAccuracy   *float64
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// Team is players sharing progress. A player is in at most one team.
type Team struct {
	ID         int64
	Name       string `gorm:"not null;size:50;uniqueIndex:idx_teams_lower_name,expression:lower(name)"`
	InviteCode string `gorm:"not null;uniqueIndex"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// TeamMembership puts one user in one team.
type TeamMembership struct {
	ID        int64
	TeamID    int64 `gorm:"not null;index"`
	Team      *Team `gorm:"constraint:OnDelete:CASCADE"`
	UserID    int64 `gorm:"not null;uniqueIndex"`
	User      *User `gorm:"constraint:OnDelete:CASCADE"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Models is every model the app's migrations manage.
var Models = []any{
	&User{}, &Location{}, &Hunt{}, &Clue{}, &Adventure{}, &Team{},
	&TeamMembership{},
}
