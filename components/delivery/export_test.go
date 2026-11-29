package delivery

// ForgetGh forgets which gh reaches GitHub, as a new process would, for a test that puts its own on
// PATH.
func ForgetGh() {
	ghMu.Lock()
	defer ghMu.Unlock()
	ghChecked = map[string]error{}
}
