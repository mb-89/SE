package other

var Exported = "x"

func Put(m map[string]int, k string) { m[k] = 1 }
func Inc(p *int)                     { *p++ }
