package main

import (
	"go/types"
	"strings"
)

// extern is what the tool knows by hand of a function outside the analysed module: its own effects, which arguments it
// may write to, whether its result may share memory with its arguments, and whether it calls the functions it is given.
type extern struct {
	eff     effect
	writes  func(i int) bool // nil: none
	aliases bool
	poly    bool
	known   bool
}

func arg0(i int) bool { return i == 0 }
func arg1(i int) bool { return i == 1 }
func anyArg(int) bool { return true }
func has(s string, l ...string) bool {
	for _, x := range l {
		if s == x || strings.HasSuffix(x, "*") && strings.HasPrefix(s, strings.TrimSuffix(x, "*")) {
			return true
		}
	}
	return false
}

// external classifies a function of the standard library or of another module by its package, receiver and name.
func external(f *types.Func) extern {
	if f == nil {
		return extern{}
	}
	name, pkg, recv, ptr := f.Name(), "", "", false
	if f.Pkg() != nil {
		pkg = f.Pkg().Path()
	}
	sig := f.Type().(*types.Signature)
	if r := sig.Recv(); r != nil {
		t := r.Type()
		if p, ok := t.(*types.Pointer); ok {
			t, ptr = p.Elem(), true
		}
		if n, ok := t.(*types.Named); ok {
			recv = n.Obj().Name()
		}
	}
	pure := extern{known: true}
	set := func(e effect) extern { return extern{known: true, eff: e} }
	mut := func(w func(int) bool) extern { return extern{known: true, writes: w} }
	polyf := false
	for i := 0; i < sig.Params().Len(); i++ {
		if _, ok := sig.Params().At(i).Type().Underlying().(*types.Signature); ok {
			polyf = true
		}
	}
	e := func() extern {
		switch pkg {
		case "mime":
			if has(name, "TypeByExtension", "ExtensionsByType", "AddExtensionType") { // the machine's own table of types
				return set(effIO)
			}
			return pure
		case "", "strconv", "unicode", "unicode/utf8", "unicode/utf16", "math", "math/bits", "cmp", "errors", "path", "html", "regexp",
			"regexp/syntax", "net/url", "embed", "iter", "go/token", "go/ast", "go/constant", "go/types", "go/version", "go/format",
			"net/netip", "hash", "crypto/subtle", "text/template/parse", "unique", "go/build/constraint", "math/cmplx":
			if recv == "Values" && pkg == "net/url" && has(name, "Set", "Add", "Del") || pkg == "go/token" && has(name, "AddFile", "AddLine", "SetLines") {
				return mut(arg0)
			}
			if pkg == "go/ast" && has(name, "SortImports") {
				return mut(anyArg)
			}
			return pure
		case "encoding/base64", "encoding/hex", "encoding/binary", "encoding/pem", "encoding/base32":
			if has(name, "Encode", "Decode", "Put*", "Read", "Append*") {
				return mut(anyArg)
			}
			return pure
		case "strings", "bytes", "encoding/json", "encoding/csv", "encoding/xml", "encoding/gob", "bufio", "text/tabwriter", "text/scanner",
			"container/heap", "container/list", "math/big", "archive/zip", "archive/tar", "compress/gzip", "compress/flate", "go/printer",
			"go/scanner", "image/png", "image", "compress/zlib", "index/suffixarray", "log/slog", "io":
			if pkg == "strings" && recv == "Replacer" || has(name, "Len", "String", "Bytes", "Text", "Err", "Cap") && ptr {
				return extern{known: true, aliases: name == "Bytes"}
			}
			switch {
			case ptr && has(name, "Decode", "Read", "ReadFrom", "WriteTo", "Copy"): // the receiver, and the value or stream it is given
				return extern{known: true, writes: anyArg}
			case ptr:
				return extern{known: true, writes: arg0, aliases: true}
			case name == "Unmarshal":
				return mut(arg1)
			case has(name, "New*"):
				return extern{known: true, aliases: true}
			case has(name, "Fprint", "Indent", "Compact", "HTMLEscape", "Push", "Pop", "Fix", "Init", "WriteString", "ReadAll", "Encode"):
				return extern{known: true, writes: arg0, aliases: name != "ReadAll"}
			case has(name, "Copy*", "ReadFull", "ReadAtLeast"):
				return mut(anyArg)
			case has(name, "TrimSpace", "Trim*", "Cut*", "Fields", "Split*") && pkg == "bytes":
				return extern{known: true, aliases: true}
			}
			return pure
		case "sort", "slices":
			if has(name, "Sort*", "Stable*", "Strings", "Ints", "Slice", "SliceStable", "Reverse", "Delete*", "Insert", "Replace", "Compact*", "Append*") && !has(name, "Sorted*") {
				return extern{known: true, writes: arg0, aliases: true}
			}
			return extern{known: true, aliases: has(name, "Grow", "Clip", "Collect", "Values", "All", "Backward", "Chunk", "Sorted*", "Max*", "Min*")}
		case "maps":
			if has(name, "Copy", "DeleteFunc", "Insert") {
				return mut(arg0)
			}
			return extern{known: true, aliases: true}
		case "fmt":
			if has(name, "Print*", "Scan*") {
				return set(effIO)
			}
			if has(name, "Fprint*", "Append*") {
				return mut(arg0)
			}
			if has(name, "Sscan*", "Fscan*") {
				return mut(anyArg)
			}
			return pure
		case "path/filepath":
			if has(name, "Abs", "Glob", "Walk*", "EvalSymlinks") {
				return set(effIO)
			}
			return pure
		case "io/fs":
			if has(name, "ReadFile", "ReadDir", "WalkDir", "Stat", "Glob", "Sub", "Open") && recv == "" || recv == "FS" {
				return set(undFS)
			}
			return pure
		case "text/template", "html/template":
			if has(name, "ParseFiles", "ParseGlob") {
				return set(effIO)
			}
			if ptr && has(name, "Execute*") {
				return mut(arg1)
			}
			if ptr && has(name, "Parse*", "Funcs", "New", "Delims", "Option") {
				return extern{known: true, writes: arg0, aliases: true}
			}
			return pure
		case "go/parser":
			if name == "ParseDir" {
				return set(effIO)
			}
			return mut(arg0)
		case "time":
			if has(name, "Now", "Since", "Until", "Sleep", "After*", "Tick", "NewTimer", "NewTicker") && !(recv == "Time" && has(name, "After*")) || has(recv, "Timer", "Ticker") {
				return set(effTime)
			}
			if name == "LoadLocation" || recv == "Time" && name == "Local" {
				return set(effIO)
			}
			return pure
		case "math/rand", "math/rand/v2", "crypto/rand", "hash/maphash":
			return set(effRandom)
		case "sync", "sync/atomic", "golang.org/x/sync/errgroup", "golang.org/x/sync/singleflight":
			return set(effConc)
		case "context":
			if has(name, "Background", "TODO", "Value", "WithValue", "Err", "Cause") {
				return pure
			}
			return set(effConc)
		case "reflect":
			if recv == "Value" && has(name, "Call*", "Method*") { // whatever that function does
				return set(undFunc)
			}
			if recv == "Value" && has(name, "Set*", "Clear", "Grow") || has(name, "Copy") {
				return mut(arg0)
			}
			return pure
		case "os":
			if has(name, "IsNotExist", "IsExist", "IsPermission", "IsPathSeparator", "Error", "Unwrap", "Expand", "NewSyscallError") {
				return pure
			}
			return set(effIO)
		case "net/http":
			if recv == "Header" || has(name, "StatusText", "CanonicalHeaderKey", "DetectContentType") {
				if has(name, "Set", "Add", "Del") {
					return mut(arg0)
				}
				return pure
			}
			return set(effIO)
		case "net":
			if has(name, "JoinHostPort", "SplitHostPort", "ParseIP", "IsLoopback", "String", "Equal", "ParseCIDR", "Error", "Timeout") {
				return pure
			}
			return set(effIO)
		case "gopkg.in/yaml.v3", "go.yaml.in/yaml/v3":
			if name == "Decode" && recv == "Decoder" {
				return mut(anyArg)
			}
			if has(name, "Unmarshal", "Decode") {
				return mut(arg1)
			}
			if recv == "Encoder" || recv == "Decoder" || has(name, "Encode", "SetString") {
				return mut(arg0)
			}
			return extern{known: true, aliases: true}
		case "runtime":
			if has(name, "GOMAXPROCS", "GC", "NumCPU", "NumGoroutine", "ReadMemStats", "Caller*", "Stack", "KeepAlive", "SetFinalizer", "AddCleanup") {
				return set(effIO)
			}
			return pure
		}
		switch {
		case strings.HasPrefix(pkg, "crypto/"):
			if has(name, "Sum*") || name == "New" || name == "New224" || name == "Equal" {
				return pure
			}
			return mut(anyArg)
		case has(pkg, "os/*", "syscall", "internal/*", "net/*", "log", "testing*", "golang.org/x/sys*", "github.com/fsnotify*", "github.com/nats-io*", "runtime/*", "flag", "expvar", "plugin", "debug/*", "go/build", "go/importer"):
			return set(effIO)
		case has(pkg, "golang.org/x/net/html*", "golang.org/x/text*"):
			return pure
		case has(pkg, "cuelang.org/*"):
			// A value of CUE does not change for its reader, but its evaluation writes into the shared context: it is pure, and not
			// safe from two goroutines.
			if name == "Decode" {
				return mut(arg1)
			}
			return extern{known: true, aliases: true}
		case has(pkg, "github.com/santhosh-tekuri*"):
			return extern{known: true, writes: arg0, aliases: true}
		}
		return extern{}
	}()
	e.poly = polyf && e.known
	return e
}
