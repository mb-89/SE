package pages

// Snapshot is what the browser script gives (stage 2): one view per width and theme, and one Shown per refusal.
type Snapshot struct {
	Views    []View  `json:"views"`
	Refusals []Shown `json:"refusals"`
}

// View is the page at one width and theme, after the load event and a quiet network.
type View struct {
	Width    int       `json:"width"`
	Theme    string    `json:"theme"`
	HTML     string    `json:"html"` // the drawn markup; each element the browser does not show carries data-se-kit-hidden
	DocWidth float64   `json:"docWidth"`
	WinWidth float64   `json:"winWidth"`
	Elements []Element `json:"elements"` // the shown elements with text of their own
	Page     string    `json:"page"`     // the page's own address
	Requests []string  `json:"requests"` // every address the page asked for, the page itself included
	Errors   []string  `json:"errors"`   // console errors and uncaught exceptions
}

// Element is one shown element with text of its own. Boxes are x, y, width, height in CSS pixels.
type Element struct {
	Where  string     `json:"where"`
	Text   string     `json:"text"`
	Box    [4]float64 `json:"box"`
	Scroll [2]float64 `json:"scroll"` // scrollWidth, scrollHeight
	Client [2]float64 `json:"client"` // clientWidth, clientHeight
	Hides  [2]bool    `json:"hides"`  // its own overflow hides the rest (hidden or clip), across and down
	Clip   []float64  `json:"clip"`   // the box of its nearest clipping parent; empty: none
	Font   float64    `json:"font"`   // computed font size in px
}

// Shown is the page after a refusal: whether the action was found and clicked, and the shown text after.
type Shown struct {
	Request string `json:"request"`
	Clicked bool   `json:"clicked"`
	Text    string `json:"text"`
}
