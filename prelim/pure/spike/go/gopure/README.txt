gopure marks each function of a Go module as pure, impure by itself (with the cause), impure only by what it calls, or undecided.

Build:  cd gopure && GOFLAGS=-mod=mod go build -o gopure .        (needs golang.org/x/tools v0.53.0)
Run:    gopure -dir <module folder> -under se/internal            (the table by package)
        -list pure|own|calls|undecided   the functions of a class with their causes
        -json                            every function with its lines, causes, and whether its key and result are plain values
        -unknown                         what the hand table std.go does not know
        -doors <packages>                the packages whose interfaces count as I/O (default se/internal/io)
        -declared                        checks each function with the line //se:pure and each one that pure.Keep takes; exit code 1 when one is refused
Check:  gopure -dir testdata/sample -doors sample/internal/io -list own      the first word of each name says the wanted answer

What counts:
- A write to memory that the function made itself is no effect. A write to memory of an argument or the receiver is one.
- A function literal counts with the function that holds it.
- A call through an interface of se/internal/io is I/O. Another interface of the module: the union of its implementers; mixed: undecided.
- A call of a function value: known at the place of the call, else undecided.
- std.go is a table by hand of the standard library, YAML and CUE. A mistake there is a mistake in the number.
- Not seen: the order of a range over a map, a panic, reads of memory that somebody else changes, unsafe, linkname.

Other files here:
- sums.py <json>: shares by kind of cause and by package, from the output of -json.
