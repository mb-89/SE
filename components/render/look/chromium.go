package look

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// The page code the browser half runs, each file one function expression.
var (
	//go:embed runtime.js
	runtimeJS string
	//go:embed chapters.js
	chaptersJS string
	//go:embed measure.js
	measureJS string
	//go:embed shot.js
	shotJS string
)

// Executable is the variable that names the Chromium to run, ahead of every place Chromium looks.
const Executable = "SE_CHROMIUM"

// ready is how long a page that marks its status (data-artifact-status) is given to say "ready";
// one that does not is measured all the same.
const ready = 15 * time.Second

// Chromium is the Browser that drives a headless Chromium through chromedp: it finds the
// executable (findChromium), launches it without a sandbox and opens the page at every view at
// once, each in a browser context of its own, as a chapter's wait for a quiet DOM is idle time
// the others fill. It answers the views in the request's order, or Skip where no Chromium is
// installed or the one found does not start.
func Chromium(ctx context.Context, r Request) (Measured, error) {
	exe, skip := findChromium()
	if skip != "" {
		return Measured{Skip: skip}, nil
	}
	options := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(exe), chromedp.NoSandbox)
	allocator, cancelAllocator := chromedp.NewExecAllocator(ctx, options...)
	defer cancelAllocator()
	browser, cancelBrowser := chromedp.NewContext(allocator)
	defer cancelBrowser()
	if err := chromedp.Do(browser); err != nil {
		if ctx.Err() != nil {
			return Measured{}, ctx.Err()
		}
		return Measured{Skip: fmt.Sprintf("the Chromium at %s does not start (%s)", exe, firstLine(err.Error()))}, nil
	}
	views := make([]View, len(r.Views))
	errs := make([]error, len(r.Views))
	var wg sync.WaitGroup
	for i, spec := range r.Views {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tab, cancel := chromedp.NewContext(browser, chromedp.WithNewBrowserContext())
			defer cancel()
			views[i], errs[i] = lookAt(tab, r, spec)
			if errs[i] != nil {
				errs[i] = fmt.Errorf("%s: %w", spec.Name, errs[i])
			}
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return Measured{}, err
	}
	return Measured{Views: views}, nil
}

// chapterRef is one chapter to visit, as chapters.js finds it.
type chapterRef struct {
	Name string `json:"name"`
	Obs  bool   `json:"obs"`
}

// lookAt opens the page in the tab of ctx at the view spec, visits each chapter and answers what
// it measured; with a shots folder and the light theme, it saves each chapter's screenshot.
func lookAt(ctx context.Context, r Request, spec ViewSpec) (View, error) {
	view := View{Name: spec.Name, Width: spec.Width, Height: spec.Height, Theme: spec.Theme,
		Errors: []Error{}, Requests: []Asked{}}
	var mu sync.Mutex
	current := "page"
	if err := chromedp.Listen(ctx, func(ev any) {
		if thrown, ok := ev.(*runtime.EventExceptionThrown); ok {
			mu.Lock()
			view.Errors = append(view.Errors, Error{Message: firstLine(exceptionMessage(thrown.ExceptionDetails)),
				Chapter: current})
			mu.Unlock()
		}
	}); err != nil {
		return view, err
	}
	declared, _ := json.Marshal(r.Declared)
	setup := chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		if _, err := cdp.Call(ctx, t, page.AddScriptToEvaluateOnNewDocument, page.AddScriptToEvaluateOnNewDocumentParams{
			Source: call(runtimeJS, string(declared))}); err != nil {
			return err
		}
		_, err := cdp.Call(ctx, t, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
			Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: spec.Theme}}})
		return err
	})
	theme, _ := json.Marshal(spec.Theme)
	if err := chromedp.Do(ctx, setup, chromedp.EmulateViewport(int64(spec.Width), int64(spec.Height)),
		chromedp.Navigate(r.URL),
		// A page that themes itself by data-theme (obs-html, the artifact convention) follows the view's scheme.
		chromedp.Evaluate[chromedp.Void](`(theme => {
			if (document.documentElement.hasAttribute("data-theme")) document.documentElement.dataset.theme = theme;
		})(`+string(theme)+`)`)); err != nil {
		return view, err
	}
	waitReady(ctx)
	list, err := chromedp.Run(ctx, chromedp.Evaluate[[]chapterRef](call(chaptersJS, "")))
	if err != nil {
		return view, fmt.Errorf("finding the chapters: %w", err)
	}
	view.Chapters = []Chapter{}
	for index, chapter := range list {
		mu.Lock()
		current = chapter.Name
		mu.Unlock()
		arg, _ := json.Marshal(map[string]any{"name": chapter.Name, "obs": chapter.Obs, "index": index})
		measured, err := chromedp.Run(ctx, chromedp.Evaluate[Chapter](call(measureJS, string(arg)),
			chromedp.EvalAwaitPromise))
		if err != nil {
			return view, fmt.Errorf("measuring the chapter %s: %w", chapter.Name, err)
		}
		view.Chapters = append(view.Chapters, measured)
		if r.Shots != "" && spec.Theme == "light" {
			file := filepath.Join(r.Shots, unsafeName.ReplaceAllString(chapter.Name, "_")+"-"+spec.Name+".png")
			if err := shoot(ctx, file, index, chapter.Obs || len(list) == 1); err != nil {
				return view, fmt.Errorf("shooting the chapter %s: %w", chapter.Name, err)
			}
		}
	}
	requests, err := chromedp.Run(ctx, chromedp.Evaluate[[]Asked](`globalThis.__deckLook.requests`))
	if err != nil {
		return view, fmt.Errorf("reading the runtime's requests: %w", err)
	}
	mu.Lock()
	defer mu.Unlock()
	view.Requests = append(view.Requests, requests...)
	return view, nil
}

// unsafeName is what a chapter's name may not keep in its screenshot's file name.
var unsafeName = regexp.MustCompile(`[^\w.-]+`)

// call is the expression that calls the function expression fn with the JSON argument arg.
func call(fn, arg string) string {
	return "(\n" + fn + "\n)(" + arg + ")"
}

// waitReady waits up to ready for a page that marks its status to say "ready", polling; it gives
// up quietly, as the page is measured all the same.
func waitReady(ctx context.Context) {
	deadline := time.Now().Add(ready)
	for {
		done, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`!("artifactStatus" in document.documentElement.dataset) ||
			document.documentElement.dataset.artifactStatus === "ready"`))
		if (err == nil && done) || time.Now().After(deadline) || ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// shoot saves the screenshot of the chapter at index to file: the full page, or the chapter's own
// box.
func shoot(ctx context.Context, file string, index int, full bool) error {
	png, err := chromedp.Run(ctx, func(ctx context.Context, t *chromedp.Target) ([]byte, error) {
		var clip page.Viewport
		if full {
			metrics, err := cdp.Call(ctx, t, page.GetLayoutMetrics, cdp.Empty{})
			if err != nil {
				return nil, err
			}
			if metrics.CSSContentSize == nil {
				return nil, errors.New("the page answers no content size")
			}
			clip = page.Viewport{Width: metrics.CSSContentSize.Width, Height: metrics.CSSContentSize.Height}
		} else {
			box, err := chromedp.Evaluate[*page.Viewport](call(shotJS, fmt.Sprint(index)))(ctx, t)
			if err != nil {
				return nil, err
			}
			if box == nil {
				return nil, fmt.Errorf("the page holds no chapter %d", index+1)
			}
			clip = *box
		}
		// As Playwright and Puppeteer do, the box is whole pixels, which the capture needs.
		x, y := math.Round(clip.X), math.Round(clip.Y)
		clip.Width, clip.Height = math.Round(clip.Width+clip.X-x), math.Round(clip.Height+clip.Y-y)
		clip.X, clip.Y, clip.Scale = x, y, 1
		if clip.Width < 1 || clip.Height < 1 {
			return nil, errors.New("it has no size to shoot")
		}
		res, err := cdp.Call(ctx, t, page.CaptureScreenshot, page.CaptureScreenshotParams{
			Format: page.CaptureScreenshotFormatPng, CaptureBeyondViewport: ptr(true), FromSurface: ptr(true),
			Clip: &clip})
		if err != nil {
			return nil, err
		}
		return res.Data, nil
	})
	if err != nil {
		return err
	}
	return os.WriteFile(file, png, 0o644)
}

func ptr[T any](v T) *T { return &v }

// exceptionMessage is an uncaught exception's message as Playwright's pageerror gives it: the
// exception's description (or its value) without its stack and its name, or the details' text.
func exceptionMessage(details *runtime.ExceptionDetails) string {
	if details == nil {
		return ""
	}
	text := details.Text
	if e := details.Exception; e != nil {
		switch {
		case e.Description != "":
			text = e.Description
		case len(e.Value) > 0:
			var s string
			if json.Unmarshal(e.Value, &s) == nil {
				text = s
			} else {
				text = string(e.Value)
			}
		default:
			text = string(e.Type)
		}
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "    at") {
			lines = lines[:i]
			break
		}
	}
	named := strings.Join(lines, "\n")
	if colon := strings.Index(named, ":"); colon >= 0 && colon+2 <= len(named) {
		return named[colon+2:]
	}
	return named
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

// findChromium answers the Chromium to run, or a reason to skip: the one Executable names; else
// the newest Playwright install (PLAYWRIGHT_BROWSERS_PATH, /opt/pw-browsers, then Playwright's
// cache folder), a full Chromium ahead of a headless shell; else the first of the usual names on
// PATH.
func findChromium() (string, string) {
	if exe := os.Getenv(Executable); exe != "" {
		if isFile(exe) {
			return exe, ""
		}
		return "", fmt.Sprintf("%s names %s, which is no file", Executable, exe)
	}
	var roots []string
	if dir := os.Getenv("PLAYWRIGHT_BROWSERS_PATH"); dir != "" && dir != "0" {
		roots = append(roots, dir)
	}
	roots = append(roots, playwrightRoots()...)
	installs := []string{
		"chromium-*/chrome-linux*/chrome",
		"chromium-*/chrome-mac*/Chromium.app/Contents/MacOS/Chromium",
		"chromium-*/chrome-mac*/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing",
		"chromium-*/chrome-win*/chrome.exe",
		"chromium_headless_shell-*/chrome-linux*/headless_shell",
		"chromium_headless_shell-*/chrome-headless-shell-*/chrome-headless-shell",
		"chromium_headless_shell-*/chrome-headless-shell-*/chrome-headless-shell.exe",
	}
	for _, root := range roots {
		for _, install := range installs {
			matches, _ := filepath.Glob(filepath.Join(root, install))
			sort.Sort(sort.Reverse(sort.StringSlice(matches)))
			for _, exe := range matches {
				if isFile(exe) {
					return exe, ""
				}
			}
		}
	}
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "chrome", "headless_shell"} {
		if exe, err := exec.LookPath(name); err == nil {
			return exe, ""
		}
	}
	return "", "no Chromium browser is installed (set " + Executable + " to one)"
}

// playwrightRoots are the folders Playwright installs its browsers in where
// PLAYWRIGHT_BROWSERS_PATH names none: the machine's shared one, then the user's cache folder.
var playwrightRoots = func() []string {
	roots := []string{"/opt/pw-browsers"}
	if cache, err := os.UserCacheDir(); err == nil {
		roots = append(roots, filepath.Join(cache, "ms-playwright"))
	}
	return roots
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
