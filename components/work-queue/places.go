package workqueue

// The roles a queue answers, in the order the queue lists them.
const (
	SE         = "se"
	Integrator = "integrator"
	Reviewer   = "reviewer"
	Worker     = "worker"
	Person     = "person"
)

// Roles are every role, in the queue's order; the agent roles are all but the person.
var Roles = []string{SE, Integrator, Reviewer, Worker, Person}

// Agent says whether a role is an agent's: every role but the person's.
func Agent(role string) bool { return role != Person && known(role) }

func known(role string) bool {
	for _, r := range Roles {
		if r == role {
			return true
		}
	}
	return false
}

// The places, each a row of the table that owns its step, its guidance and its templates.
const (
	Held           = "Held"
	Next           = "Next"
	Waiting        = "Waiting for the integrator"
	Stuck          = "Stuck"
	Review         = "Review"
	Escalations    = "Escalations"
	Due            = "Due"
	NeedsYou       = "Needs you"
	OwnerSteps     = "Owner steps"
	ClarifyBacklog = "Clarify backlog"
	OpenNotes      = "Open notes"
	NotDelivered   = "Not delivered"
	Paused         = "Paused"
	Partial        = "Partial"
	Nothing        = "Nothing"
)

// Place is one row of the table: what an item in it asks of its role, the guidance notes to read
// before and the templates its step fills, by name.
type Place struct {
	Name      string
	Step      string
	Guidance  []string
	Templates []string
}

// Places is the table of places: the one owner of each place's step, guidance and templates.
var Places = map[string]Place{
	Held: {Held, "resume the held ticket: work_tickets.py move it back to todo and work it",
		[]string{"guidance-comes-first"}, []string{"ticket"}},
	Next: {Next, "work it: a worker session on its branch (work_tickets.py start --issue <n>)",
		[]string{"guidance-comes-first", "tests-spawn-no-processes"}, []string{"field-report"}},
	Waiting: {Waiting, "review and land it: work_tickets.py integrate",
		[]string{"flake-at-base"}, []string{"landing", "merge-message"}},
	Stuck: {Stuck, "take the remedy the finding names", []string{}, []string{}},
	Review: {Review, "review it cold: review.py brief, then review.py file",
		[]string{}, []string{"review"}},
	Escalations: {Escalations, "present it to the person with the decision skill",
		[]string{}, []string{"decision", "escalation"}},
	Due:            {Due, "start its agent in its own session", []string{}, []string{"retro", "overhaul"}},
	NeedsYou:       {NeedsYou, "decide it with SE", []string{}, []string{"decision"}},
	OwnerSteps:     {OwnerSteps, "take the owner step the issue names", []string{}, []string{}},
	ClarifyBacklog: {ClarifyBacklog, "clarify", []string{"guidance-comes-first"}, []string{"work"}},
	OpenNotes: {OpenNotes, "resolve the note (work_tickets.py review-note) or resume the held ticket",
		[]string{}, []string{"ticket"}},
	NotDelivered: {NotDelivered, "file it as a work issue (work_tickets.py file), or name it in an open one",
		[]string{"guidance-comes-first"}, []string{"work"}},
	Paused:  {Paused, "wait: nothing starts, lands or is routed until the owner closes the pause issue", []string{}, []string{}},
	Partial: {Partial, "ask again once the core has read the work root (se work-queue reads it)", []string{}, []string{}},
	Nothing: {Nothing, "nothing to do", []string{}, []string{}},
}

// Actionable are each role's places that hold work, in the role's place order.
var Actionable = map[string][]string{
	Worker:     {Held, Next},
	Integrator: {Waiting, Stuck, Next},
	Reviewer:   {Review},
	SE:         {Escalations, Stuck, Due, Next},
	Person:     {NeedsYou, OwnerSteps},
}

// Idle are the places an agent role's queue continues with once its actionable places are empty.
var Idle = []string{ClarifyBacklog, OpenNotes, NotDelivered}

// FindingRole is which role takes the remedy of a fleet finding of a kind (components/fleet
// Kinds); a kind it does not name is for no agent: the person's finding is the person's own
// place, and the starting work is neither stuck nor stray.
var FindingRole = map[string]string{
	"failed check":       Integrator,
	"conflict":           Integrator,
	"stray branch":       Integrator,
	"no branch":          SE,
	"quiet branch":       SE,
	"impossible block":   SE,
	"block cycle":        SE,
	"stopped on a limit": SE,
}
