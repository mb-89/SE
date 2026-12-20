# Old scripts: port or drop

The scripts of iteration 1, as the old handover listed them (moved here on 20 Dec, HND1). RG1.1's test reads this list.

## Scripts: port or drop

Everything SE ships or tests is Go. Scripts on `concept-research`: 41 files.

| Scripts | Verdict |
|---|---|
| `RUNME`, `RUNME.ps1` | Keep: the bootstrap |
| `tools/trace.py` | Port into `se trace` |
| `tools/pugh.py`, `ch5/i2/note51.py`, `ch5/i2/build51.py` | Port: chapter 5 step tools |
| `ch4/step42.py`, `step43.py`, `step44.py` | Port: chapter 4 step tools |
| `ch6/check62.py`, `ch6/iface.py` | Port into `se check` |
| `ch7/lint.py`, `claims.py`, `matrix.py`, `waves.py`, `scaffold.py`, `units.py` | Port: chapter 7 tools |
| `tools/board.py`, `tools/export_board.py`, `book/gen.py`, `book/build.sh` | Drop when the board goes |
| Board writers and exporters in `ch4` to `ch8`, `ch6/contracts.py`, `ch6/designs.py`, `ch7/export_reqs.py`, `ch8/gate8.py` | Drop; their data moves into the repository |
| `ch8/build.py`, `ch8/blockscan.sh` | Drop: `se push` and F38 replace them |
| `ch6/evidence/*.py` | Keep frozen as spike evidence |
| Branch `main` (the old SE, 272 script files) | Prior art only |

