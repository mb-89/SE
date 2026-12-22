// The template se-std/step/user-stories (TPL1.11). Step 2.1: who wants what and why, with criteria.

import (
	"list"
	"strings"
)

template: {name: "step/user-stories", version: "1.0.0", ancestry: ["se-std/step"]}

// US and a number, such as US1.
#US: =~"^US[0-9]+$"

// The ID of a story, a dot and a number, such as US1.1.
#USC: =~"^US[0-9]+\\.[0-9]+$"

// UserStories is the open shape; #UserStories is the closed template.
UserStories: {
	Step
	step: "2.1"
	stories!: [_, ...] & [...close({
		id!:      #US
		as_a!:    #Text
		i_want!:  #Text
		so_that!: #Text
		// Where the need comes from: a document, a role or an ID.
		source!: #Text
	})]
	acceptance_criteria!: [_, ...] & [...close({
		id!:    #USC
		story!: or(_stories)
		// One result that somebody can see.
		criterion!: #Text
	})]
	_stories: [for s in stories {s.id}]
	_with: [for c in acceptance_criteria {c.story}]
	_rules: {
		"each story has an ID of its own": {at: "/stories", holds: list.UniqueItems(_stories)}
		"each criterion has an ID of its own": {at: "/acceptance_criteria", holds: list.UniqueItems([for c in acceptance_criteria {c.id}])}
		"the ID of a criterion starts with that of its story": {
			at: "/acceptance_criteria"
			holds: !list.Contains([for c in acceptance_criteria {strings.HasPrefix(c.id, c.story+".")}], false)
		}
		"each story has a criterion": {
			at: "/acceptance_criteria"
			holds: !list.Contains([for s in _stories {list.Contains(_with, s)}], false)
		}
	}
}

#UserStories: UserStories
