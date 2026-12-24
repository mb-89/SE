package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// SE_REAL=1: the module voice in the real daemon reads the last message of a turn, and the next prompt brings the hint.
//
// serves: F32.h
func TestRealAMessageIsChecked(t *testing.T) {
	r := newFaultRig(t)
	post := func(more map[string]any) string {
		m := map[string]any{"session_id": "s-1", "cwd": r.proj}
		for n, v := range more {
			m[n] = v
		}
		b, _ := json.Marshal(m)
		q, _ := http.NewRequest(http.MethodPost, r.url, bytes.NewReader(b))
		q.Header.Set("Authorization", "Bearer "+r.token)
		q.Header.Set("Content-Type", "application/json")
		res, err := (&http.Client{Timeout: 5 * time.Second}).Do(q)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out, _ := io.ReadAll(res.Body)
		return string(out)
	}
	began := time.Now()
	end := post(map[string]any{"hook_event_name": "Stop", "last_assistant_message": "The page utilizes a cache."})
	t.Logf("the hook took %v", time.Since(began))
	next := post(map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": "go on"})
	if end != "{}" || !strings.Contains(next, "chk-011") {
		t.Errorf("the end of the turn: %s\nthe next prompt: %s\nwant no word, then the hint", end, next)
	}
}
