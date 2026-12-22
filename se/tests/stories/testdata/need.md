# Need

## Who and why

A test engineer builds a test rig that presses brake pads. Today they work out the clamp force by hand for each piston.
The tool gives the force at once.

## Not in it

No drawing of the rig, and no control of the pump.

- R1: It gives the clamp force for a pressure in bar and a piston diameter in mm.
  Check: run `go run ./src 200 32` and see `force 16085 N`.
