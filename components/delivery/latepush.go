// se:template se/go-package 1.0.0

package delivery

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// A push of a work branch after its delivery, named at the push instead of at the landing
// (docs/fleet.md "Late push"). `deliver` (and, without gh, `stop-check --pull`) records the tip it
// delivered in the checkout, `.se/work/delivered-tip.json`: the branch and its commit. The pre-push
// hook's guard, `verified`, asks LateVerdict about every push: a push of that branch with another
// commit makes the delivery stale, as the integrator's read-back of the field report's Branch tip
// would refuse it, so it prints one line saying so and that `deliver` must run again after the push.
// se.toml `[deliver] late_push` says what that line does: "warn" (built in) lets the push through,
// "refuse" refuses it. `push --redeliver` records the tip it pushes first, the redelivery's own push
// without gh.

// DeliveredTipRecord is the record's file name in the checkout's ticket folder.
const DeliveredTipRecord = "delivered-tip.json"

// lateModes are what se.toml `[deliver] late_push` may say, the first built in.
var lateModes = []string{"warn", "refuse"}

// Delivered is the delivered branch and its tip.
type Delivered struct {
	Branch string `json:"branch"`
	Tip    string `json:"tip"`
}

// LateVerdict is what the guard says about one push: the line to print, and whether it refuses it.
type LateVerdict struct {
	Line   string
	Refuse bool
}

func deliveredPath(work string) string { return filepath.Join(work, DeliveredTipRecord) }

// LoadDelivered is the delivered branch and tip recorded in work (`.se/work`); nil without a
// readable record.
func LoadDelivered(work string) *Delivered {
	data, err := os.ReadFile(deliveredPath(work))
	if err != nil {
		return nil
	}
	var raw map[string]any
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	branch, tip := text(raw["branch"]), text(raw["tip"])
	if branch == "" || tip == "" {
		return nil
	}
	return &Delivered{Branch: branch, Tip: tip}
}

// text is a JSON value as Python's str() writes a string, "" for none or an empty one.
func text(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "True"
		}
		return "False"
	default:
		return fmt.Sprint(x)
	}
}

// RecordDelivered records tip as the delivered commit of branch in work; the record it replaced.
func RecordDelivered(work, branch, tip string) (*Delivered, error) {
	before := LoadDelivered(work)
	if err := os.MkdirAll(work, 0o755); err != nil {
		return before, err
	}
	data, _ := json.MarshalIndent(Delivered{Branch: branch, Tip: tip}, "", "  ")
	return before, os.WriteFile(deliveredPath(work), append(data, '\n'), 0o644)
}

// RestoreDelivered puts back the record RecordDelivered replaced: none, or the one it returned.
func RestoreDelivered(work string, before *Delivered) error {
	if before == nil {
		err := os.Remove(deliveredPath(work))
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	_, err := RecordDelivered(work, before.Branch, before.Tip)
	return err
}

// LateMode is se.toml `[deliver] late_push` of root: warn (built in) or refuse.
func LateMode(root string) (string, error) {
	table, err := seTable(root, "deliver")
	if err != nil {
		return "", err
	}
	value, has := table["late_push"]
	if !has {
		return lateModes[0], nil
	}
	for _, mode := range lateModes {
		if value == mode {
			return mode, nil
		}
	}
	return "", refuse("%s: deliver.late_push must be one of %s (built in %s); got %s",
		filepath.Join(root, "se.toml"), strings.Join(lateModes, ", "), lateModes[0], pyRepr(value))
}

// LatePush is the guard's word on a push of commit to remoteRef: none where nothing was delivered,
// the ref is not the delivered branch, or the commit is the delivered tip.
func LatePush(delivered *Delivered, remoteRef, commit, mode string) *LateVerdict {
	if delivered == nil || remoteRef != "refs/heads/"+delivered.Branch || sameCommit(commit, delivered.Tip) {
		return nil
	}
	where := fmt.Sprintf("late push: %s was delivered at %s and ", delivered.Branch, short(delivered.Tip))
	if mode == "refuse" {
		return &LateVerdict{Refuse: true, Line: "error: " + where + "this push would move it to " + short(commit) +
			`, making the delivery stale; se.toml [deliver] late_push = "refuse" refuses it: push it through ` +
			"work_tickets.py deliver, or without gh work_tickets.py push --redeliver"}
	}
	return &LateVerdict{Line: "warning: " + where + "this push moves it to " + short(commit) +
		": the delivery is now stale and the integrator will refuse it; run work_tickets.py deliver again after this push"}
}

// sameCommit says whether two commit names, either abbreviated, name the same commit
// (git_door.py `same_commit`).
func sameCommit(a, b string) bool {
	return a != "" && b != "" && (strings.HasPrefix(a, b) || strings.HasPrefix(b, a))
}

// short is a commit's first twelve characters, as the guards name one.
func short(commit string) string {
	if len(commit) > 12 {
		return commit[:12]
	}
	return commit
}

// pyRepr is a TOML value as Python's repr() names it in a refusal.
func pyRepr(v any) string {
	switch x := v.(type) {
	case string:
		return "'" + strings.ReplaceAll(x, "'", `\'`) + "'"
	case bool:
		if x {
			return "True"
		}
		return "False"
	default:
		return fmt.Sprint(x)
	}
}
