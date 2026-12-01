package admin

import (
	"errors"
	"maps"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/form"
	"amadan.net/rastrillo/rastrillo/op"
)

// fields declares each named field as plain text: the admin forms check
// their own values, with Rails' messages.
func fields(names ...string) []form.Field {
	declared := make([]form.Field, len(names))
	for index, name := range names {
		declared[index] = form.Field{Name: name}
	}
	return declared
}

// values is what a form holds, by field name: what was posted, or a
// record's columns for an edit form.
type values map[string]string

func echoOf(parsed *form.Parsed) values {
	if parsed == nil {
		return values{}
	}
	return values(maps.Clone(parsed.Echo()))
}

// problems collects a form's field errors, then refuses with them all.
type problems map[string]string

func (found problems) add(field, message string) {
	if _, already := found[field]; !already {
		found[field] = message
	}
}

func (found problems) err() error {
	if len(found) == 0 {
		return nil
	}
	return op.Invalid{Fields: found}
}

// required adds "<Label> can't be blank" for an empty field.
func (found problems) required(input values, field, label string) {
	if strings.TrimSpace(input[field]) == "" {
		found.add(field, label+" can't be blank")
	}
}

// decimal reads a number field, adding "<Label> is not a number".
func (found problems) decimal(
	input values, field, label string,
) (float64, bool) {
	text := strings.TrimSpace(input[field])
	if text == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		found.add(field, label+" is not a number")
		return 0, false
	}
	return value, true
}

// whole reads an optional whole number field; empty is nil.
func (found problems) whole(
	input values, field, label string,
) *int64 {
	text := strings.TrimSpace(input[field])
	if text == "" {
		return nil
	}
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		found.add(field, label+" must be a whole number")
		return nil
	}
	return &value
}

// list splits a comma-separated field, dropping empty items.
func list(text string) []string {
	items := []string{}
	for item := range strings.SplitSeq(text, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

// lines splits a field one item a line, dropping empty lines: hints
// are sentences, and many hold commas.
func lines(text string) []string {
	items := []string{}
	for item := range strings.Lines(text) {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

// again shows a form page again with what was posted and what is wrong.
type again struct {
	page   string
	parsed *form.Parsed
	data   map[string]any
}

func (shown again) ShowAgain(
	visit *action.Visit, status int, errors form.Errors,
) {
	data := maps.Clone(shown.data)
	if data == nil {
		data = map[string]any{}
	}
	data["Form"] = echoOf(shown.parsed)
	data["Errors"] = map[string]string(errors)
	data["Section"] = "admin"
	visit.Render(shown.page, status, data)
}

// formData is what a form page draws: its values, and the id of the
// record it edits, 0 for a new one.
func formData(input values, id int64) map[string]any {
	return map[string]any{"Section": "admin", "Form": input, "ID": id}
}

// found maps a missing row to a 404.
func found(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return op.NotFound{}
	}
	return err
}

func asInvalid(err error) (op.Invalid, bool) {
	var invalid op.Invalid
	return invalid, errors.As(err, &invalid)
}
