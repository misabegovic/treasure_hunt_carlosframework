package core

import "os"

// Conference is the event the app is branded for: the one place to
// rebrand it, through CONFERENCE_* environment variables. The defaults
// are RubyConf Austria 2026, the example the app ships with.
type Conference struct {
	Name         string
	ShortName    string
	City         string
	Dates        string
	ThemeColor   string
	WebsiteURL   string
	ContactEmail string
}

// ConferenceFromEnv reads the branding, falling back to each default.
func ConferenceFromEnv(getenv func(string) string) Conference {
	read := func(name, fallback string) string {
		if value := getenv("CONFERENCE_" + name); value != "" {
			return value
		}
		return fallback
	}
	return Conference{
		Name:         read("NAME", "RubyConf Austria 2026"),
		ShortName:    read("SHORT_NAME", "RubyConf Treasure Hunt"),
		City:         read("CITY", "Vienna"),
		Dates:        read("DATES", "May 29–31, 2026"),
		ThemeColor:   read("THEME_COLOR", "#e30818"),
		WebsiteURL:   read("WEBSITE_URL", "https://rubyconf.at"),
		ContactEmail: read("CONTACT_EMAIL", "info@rubyconf.at"),
	}
}

// DefaultConference is the branding read from this process's environment.
func DefaultConference() Conference { return ConferenceFromEnv(os.Getenv) }
