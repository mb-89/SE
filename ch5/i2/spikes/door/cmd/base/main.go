// Command base is the size reference: JSON and the standing file read, no transport.
package main

import (
	"door/client"
	"fmt"
	"os"
)

func main() {
	a, t := client.Standing(os.Getenv("DOOR_DIR"))
	fmt.Println(a, t, len(client.Body(10)))
}
