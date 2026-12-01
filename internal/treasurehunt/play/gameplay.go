package play

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"

	"amadan.net/rastrillo/rastrillo/action"
	"amadan.net/rastrillo/rastrillo/flash"
	"amadan.net/rastrillo/rastrillo/form"

	"treasurehunt/internal/treasurehunt/core"
)

// The fields the location check's form posts, which the page's script
// fills from the device's position.
var readingFields = []form.Field{
	{Name: "latitude"}, {Name: "longitude"}, {Name: "accuracy"},
}

func (deps *Deps) locationCheck(visit *action.Visit) {
	parsed, err := visit.ReadForm(readingFields...)
	if visit.Refused(err) {
		return
	}
	adventure, err := deps.adventure(visit)
	if visit.Refused(err) {
		return
	}
	back := core.AdventurePage.For(adventure.ID)
	check, err := deps.checkReading(visit, &adventure, parsed)
	if alerted(visit, err, back) {
		return
	}
	flashCheck(visit, check)
	visit.Redirect(back)
}

// checkReading reads the position from the form and checks it.
func (deps *Deps) checkReading(
	visit *action.Visit, adventure *core.Adventure, parsed *form.Parsed,
) (core.Check, error) {
	reading, ok := newReading(parsed)
	if !ok {
		return core.Check{}, refusal("Latitude and longitude are required")
	}
	return deps.Game.CheckLocation(visit.Context(), adventure, reading)
}

// flashCheck words the check's result by how close it came.
func flashCheck(visit *action.Visit, check core.Check) {
	flash.Set(visit.Response(), visit.Request(),
		"check-"+check.Temperature.Level, check.Temperature.Message)
}

func (deps *Deps) clueClaim(visit *action.Visit) {
	token, adventure, err := deps.claimInput(visit)
	if visit.Refused(err) {
		return
	}
	back := core.AdventurePage.For(adventure.ID)
	err = deps.Game.Claim(visit.Context(), &adventure, token)
	if alerted(visit, err, back) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash(solvedMessage(adventure))
	visit.Redirect(back)
}

// claimInput reads the claim's token, then the adventure it is for.
func (deps *Deps) claimInput(
	visit *action.Visit,
) (string, core.Adventure, error) {
	parsed, err := visit.ReadForm(form.Field{Name: "claim_token"})
	if err != nil {
		return "", core.Adventure{}, err
	}
	adventure, err := deps.adventure(visit)
	return parsed.String("claim_token"), adventure, err
}

func (deps *Deps) forceClaimConfirm(visit *action.Visit) {
	adventure, err := deps.adminAdventure(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("play/force-claim", http.StatusOK, map[string]any{
		"Adventure": adventure})
}

func (deps *Deps) forceClaim(visit *action.Visit) {
	adventure, err := deps.adminAdventure(visit)
	if visit.Refused(err) {
		return
	}
	back := core.AdventurePage.For(adventure.ID)
	err = deps.Game.ForceClaim(visit.Context(), &adventure)
	if alerted(visit, err, back) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash(solvedMessage(adventure))
	visit.Redirect(back)
}

func (deps *Deps) hintReveal(visit *action.Visit) {
	adventure, err := deps.adventure(visit)
	if visit.Refused(err) {
		return
	}
	back := core.AdventurePage.For(adventure.ID)
	hint, err := deps.Game.RevealHint(visit.Context(), &adventure)
	if alerted(visit, cooldownRefusal(err), back) {
		return
	}
	visit.Flash(hintMessage(hint))
	visit.Redirect(back)
}

func (deps *Deps) abandonConfirm(visit *action.Visit) {
	adventure, err := deps.adventure(visit)
	if visit.Refused(err) {
		return
	}
	visit.Render("play/abandon", http.StatusOK, map[string]any{
		"Adventure": adventure})
}

func (deps *Deps) abandon(visit *action.Visit) {
	adventure, err := deps.adventure(visit)
	if visit.Refused(err) {
		return
	}
	err = deps.Game.Abandon(visit.Context(), &adventure)
	if alerted(visit, err, core.AdventurePage.For(adventure.ID)) {
		return
	}
	deps.Notify(standingsTopic)
	visit.Flash("Adventure abandoned.")
	visit.Redirect(core.HuntPage.For(adventure.HuntID))
}

// adminAdventure is any adventure, for an admin; a player is refused as
// Rails refused them, with no sign of whose it is.
func (deps *Deps) adminAdventure(
	visit *action.Visit,
) (core.Adventure, error) {
	if !viewer(visit).User.Admin {
		return core.Adventure{}, errForbidden
	}
	return deps.adventure(visit)
}

func solvedMessage(adventure core.Adventure) string {
	if adventure.Status == core.Completed {
		return "Route cleared! Every clue is solved."
	}
	return "Clue solved! On to the next one."
}

func hintMessage(hint core.Hint) string {
	if hint.Text == "" {
		return "All hints have been revealed"
	}
	return "Hint revealed."
}

// cooldownRefusal words a hint asked for too soon with the wait left.
func cooldownRefusal(err error) error {
	var cooldown core.HintCooldownError
	if !errors.As(err, &cooldown) {
		return err
	}
	minutes := int(math.Ceil(time.Until(cooldown.Until).Minutes()))
	return refusal(fmt.Sprintf("%s (%d min left).", cooldown.Error(),
		max(minutes, 1)))
}
