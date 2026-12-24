package learn

import (
	sio "se/internal/io"
	"se/internal/private"
)

// Setting gives the value of a setting and the scope that it comes from.
func Setting(x sio.IO, key string) (value any, scope string) {
	var v struct {
		Value any
		Scope string
	}
	_ = Into(x, "E2.setting", `{"key": "`+key+`", "release": true}`, &v) // a value always comes
	return v.Value, v.Scope
}

// PrivateList gives the list of the private check: the public list, with the person's own at the path of the setting.
func PrivateList(x sio.IO) (*private.List, error) {
	at, _ := Setting(x, private.KeyList)
	where, _ := at.(string)
	return private.LoadFrom(x, private.Config{List: where})
}
