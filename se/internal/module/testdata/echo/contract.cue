// The contract of the test module echo (MOD1.15): the request that it answers and the value that it writes.
package msg

#requests: "echo/say": {
	asks:    "request"
	answers: "answer"
	does:    "says the text of the ask after the prefix of the setting echo.prefix"
	assume: args: close({text?: #Text, loud?: bool})
	guarantee: #Answer & {text: #Text}
}

#values: "echo/last": {
	type:  "state"
	holds: "the last text that echo said"
	invariant: #State & {kind: "status", values: {text: #Text}}
	default: #Unknown
}
