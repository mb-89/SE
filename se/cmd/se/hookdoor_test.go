package main

import (
	"reflect"
	"testing"
)

// The hook door gets each command that it can have: one that is missing is a rule that judges nothing, without a word.
func TestTheHookDoorHasEachCommand(t *testing.T) {
	c := reflect.ValueOf(agentCommands())
	for i := range c.NumField() {
		if c.Field(i).IsNil() {
			t.Errorf("the hook door has no %s", c.Type().Field(i).Name)
		}
	}
}
