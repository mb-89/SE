// Package logic: each function below is impure and declared pure.
package logic

import (
	"fmt"
	"maps"
	"mime"
	"os"
	"reflect"
	"slices"
	"strings"
	"time"
	"unsafe"

	"brk/other"
	"brk/pure"
)

var home = os.Getenv("HOME")
var count int
var table = map[string]int{}
var list = []int{3, 1, 2}
var hook = func() string { return "a" }

type cfg struct{ v string }

var conf = &cfg{"a"}

func bump()          { other.Inc(&count) }
func fill(k string)  { other.Put(table, k) }
func drop(k string)  { delete(table, k) }
func order()         { slices.Sort(list) }
func set(s string)   { conf.v = s }
func SetHook(f func() string) { hook = f }

//se:pure
func ReadsEnvironmentAtInit() string { return home }

//se:pure
func ReadsAnIntThatAnotherPackageChanges() int { return count }

//se:pure
func ReadsAMapThatAnotherPackageFills(k string) int { return table[k] }

//se:pure
func ReadsASliceThatIsSorted() int { return list[0] }

//se:pure
func ReadsAStructBehindAPointer() string { return conf.v }

//se:pure
func CallsAHook() string { return hook() }

//se:pure
func LocalTimeZone(s int64) string { return time.Unix(s, 0).Format(time.RFC3339) }

//se:pure
func LocalTimeZoneByDate() int64 { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local).Unix() }

//se:pure
func MimeTableOfTheMachine(p string) string { return mime.TypeByExtension(p) }

//se:pure
func ByReflect() string {
	return reflect.ValueOf(os.Getenv).Call([]reflect.Value{reflect.ValueOf("HOME")})[0].String()
}

type noisy struct{}

func (noisy) String() string { return time.Now().String() }

//se:pure
func ByStringer() string { return fmt.Sprint(noisy{}) }

//se:pure
func ByAddress() string { x := 1; return fmt.Sprintf("%p", &x) }

//se:pure
func ByUnsafeAddress() uintptr { x := new(int); return uintptr(unsafe.Pointer(x)) }

//se:pure
func MapOrder(m map[string]int) []string { return slices.Collect(maps.Keys(m)) }

//se:pure
func MapOrderByRange(m map[string]int) (l []string) {
	for k := range m {
		l = append(l, k)
	}
	return l
}

type lines struct{ s []string }

//se:pure
func ReadsBehindAPointer(p *lines) (int, error) { return len(p.s), nil }

var Kept = pure.Keep(ReadsBehindAPointer)

//se:pure
func Panics(s string) (int, error) { return len(strings.Split(s, ",")[7]), nil }

var KeptPanics = pure.Keep(Panics)

type list2 struct{ l []string }

//se:pure
func Spare(s string) (list2, error) { return list2{append(make([]string, 0, 8), s)}, nil }

var KeptSpare = pure.Keep(Spare)
