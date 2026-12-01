package admin

import (
	"regexp"
	"strings"

	"gorm.io/gorm"
)

// imported is one line of a bulk import: the account it made, with its
// password, or why it made none.
type imported struct {
	Email, Password, Problem string
}

var separators = regexp.MustCompile(`[\n,;]+`)

// importAttendees adds a player for each address in the text, split on
// newlines, commas and semicolons, duplicates dropped, as Rails did.
func importAttendees(tx *gorm.DB, text string) (created, refused []imported) {
	seen := map[string]bool{}
	for _, address := range separators.Split(text, -1) {
		address = strings.TrimSpace(address)
		if address == "" || seen[address] {
			continue
		}
		seen[address] = true
		user, secret, err := addAttendee(tx, values{"email": address})
		if err != nil {
			refused = append(refused, imported{Email: address,
				Problem: problemOf(err)})
			continue
		}
		created = append(created, imported{Email: user.Email,
			Password: secret})
	}
	return created, refused
}

func problemOf(err error) string {
	if invalid, ok := asInvalid(err); ok {
		return invalid.Fields["email"]
	}
	return "Could not be saved"
}
