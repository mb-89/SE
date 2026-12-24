# The ports of the doors: could each package name only what it uses?

**Bottom line.** Yes, but it does not bring half either, and it costs more than it looks. With the ten cuts, small interfaces bring the reach from 29 % to about 25 %. They cost about
1,200 lines, 505 functions change their head, and 127 test files follow. And one new question to Git would then stand in 9 packages, where it stands in one today.

What we propose: **small interfaces only at the edge**, in a package that asks for at most five things and hands nothing on. In the middle, hand in facts and not doors: that is what
cuts 3 and 4 do. The numbers are simulated, and nothing is tried.

## Today

`sio.IO` has a field for each port: Git, files, programs, the clock, the system, and more. 67 packages import `se/internal/io`. Only 24 of them name `sio.IO`, 575 times. The other 43 want one
port, an error such as `ErrNotFound`, or a constant.

## The sketch

Today each function takes all doors:

    func Behind(x sio.IO) (int, error) { ... x.VCS.Remotes() ... }

With a small interface, the package says what it asks for, and Go checks that the real door has it:

    // git is what this package asks of version control.
    type git interface {
        Remotes() ([]say.Remote, error)
        RemoteTags(remote string) ([]say.Tag, error)
    }

    func Behind(g git) (int, error) { ... g.Remotes() ... }

- Only `app` and the programs in `cmd` still know all doors. They hand each package its part.
- The types that cross the border, such as a commit or a tag, need one small package that nobody changes often.
- The description of each method stands beside its real door, and no longer in `io.go`.

## The five ports that most packages use

"Handed on" is the cost that one does not see at first. A package that gives its door to another one must carry the methods of that one too, and so on to the top.

| Port | Its methods | Packages that ask | Lines of methods for these | Lines with what is handed on | Changes among the last 200 commits | Points it brings, today | After the ten cuts |
|---|---|---|---|---|---|---|---|
| Files | 15 | 29 | 118 | 206 | 3 | 0.5 | 1.1 |
| Clock | 4 | 21 | 37 | 68 | 0 | 0 | 0 |
| Git | 50 | 14 | 127 | 454 | 6 | 0.8 | 1.8 |
| Programs | 10 | 8 | 20 | 106 | 0 | 0 | 0 |
| System | 12 | 8 | 24 | 98 | 0 | 0 | 0 |
| The helpers beside the ports: home, quotes, trailers | | | | | 4 | 1.0 | 1.4 |

- Together: from 42.6 to 40.3 today, and from 29.4 to 25.1 after the ten cuts.
- **A port that nobody changes costs no reach.** So the clock, the programs and the system can stay as they are.
- **The helpers are the cheapest part.** `home.go`, `quote.go` and `withtrailer.go` are no ports. Three small packages for them bring 1.4 points, with no interface.

## The cheaper shape

Each port gets a package of its own, and a function takes the port and not all of `sio.IO`. No small interfaces.

| | Today | After the ten cuts |
|---|---|---|
| Git in its own package | 1.1 | 1.3 |
| Files in its own package | 0.2 | 0.2 |
| The helpers | 0.7 | 1.0 |
| The reach then | 40.5 | 27.0 |

It gives more than half of the gain at a small part of the lines. A new question to Git stands in one place, as today. But each user of the port is reached: Git 65 % of SE, files 82 %.

## Why the number alone misleads here

The 50 methods of Git would stand in 454 lines, so each one in 9 interfaces. Who adds a question to Git deep in `state` then changes every package between it and the top. The reach falls, for
no import shows it, and the work grows. The simulation does not count these changes. Whoever takes this way in the contest shows both: the reach, and the files that one new question touches.

## What would bring half

Neither shape: 25 % is the best number we have. After it no large cause is left. The rest is spread over a dozen packages with 1 or 2 points each: `checks`, `io/files`, `cli`, `items`,
`resolve`, `testsel`, `settings`. To get to 21 %, SE must have fewer layers between these, and not only thinner imports.

## How it was counted

As in `reach.md`, at 307adf008 of `provisional/sentinel`, over the same commits. The changes of `io.go` were given to the port that they changed. A change of a type that crosses the border still reaches
all its users.
