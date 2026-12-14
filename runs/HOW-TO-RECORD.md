# How to record a benchmark run

A benchmark record is one folder `runs/<date>-<benchmark>-<stage>/` with a `README.md` of three sections:

1. **What ran**: the benchmark, SE, the harness, the model and every tool, each with its exact version or commit id.
2. **Reproduce**: the commands that start the run from nothing.
3. **Results**: one small table, per task and arm: score, tokens, minutes, USD.

Put no transcript, message log, per-step dump or archive in Git. Put no file over 1 MB in Git (DEC-U60). Raw output stays on the machine that ran it.

## Make the Results table

Use `record-table.py` in this folder. It reads a run ledger and writes the Markdown table:

```sh
python3 runs/record-table.py icaehalf <raw>/ledger.jsonl runs/<run>/stage2-split-icae.json   # ICAE-Bench
python3 runs/record-table.py scbhalf <raw>/ledger.jsonl                                       # SlopCodeBench
```

Copy the ledger into the record only if it is smaller than 50 KB. If it is larger, keep only the table.

## Where the harnesses write raw output now

### ICAE-Bench harness: branch `bench/icae-pilot`, commit `1948126`

| File and line | What it writes into the folder `-out` |
|---|---|
| `se/bench/icae/run.go:48` | The flag `-out`: "result folder: ledger.jsonl, transcripts/, logs/". |
| `se/bench/icae/run.go:65-69` | It makes `transcripts/` and `logs/` in `-out`. |
| `se/bench/icae/run.go:79` | Per-run log `logs/<run>.log`. |
| `se/bench/icae/run.go:106,154,159,275,283,321` | Per-run dumps `logs/<run>-install.log`, `-setup.log`, `-eval.log`, `-record.json`, `-docker.log`. |
| `se/bench/icae/run.go:177-180` | The stream-json transcript `transcripts/<run>.jsonl` and `.jsonl.times`. |
| `se/bench/icae/run.go:249` | SE's files of each run, into `se-files/<run>/`. |
| `se/bench/icae/run.go:314-318` | Per-step data `se_steps` in each ledger row. This made the stage 2 ledger 254 KB. |
| `se/bench/icae/report/stage2.sh:25,46-47` | One driver output per job, `lanes/<run>.out`, in the result folder. |
| `se/bench/icae/report/pilot-arm.sh:9` | One output per lane, `lane-<arm>-<task>.out`, in the current folder. |
| `se/bench/icae/report/packcode.py:11-13` | The archive `agent-code-and-eval.tar.xz` in the result folder. |
| `se/bench/icae/README.md:64` | The stage 2 command puts `-out` inside the repository: `/home/user/SE/bench/results/<date>-icae-stage2`. |

The fault: `-out` is a folder in the Git checkout, and everything above goes into it. Then a commit of the folder commits the raw output.

Change:

1. `README.md:64` and `stage2.sh:3`: give `-out` a folder outside the repository, for example `/home/user/bench/out/<run>`.
2. `run.go:48`: change the help text to "raw output folder; keep it outside the repository". Make `run` refuse an `-out` inside a Git work tree (`git -C <out> rev-parse` succeeds).
3. `run.go:314-318`: keep `se_steps` in a separate file in `-out`, not in the ledger row.
4. `packcode.py`: do not use it for a record. Delete it, or write its archive only to the raw folder.
5. After the run, write the record by hand: `run.json` facts into "What ran", the commands into "Reproduce", and `record-table.py` output into "Results".

### SlopCodeBench harness: branch `bench/scb-pilot`, commit `de817b1`

| File and line | What it writes |
|---|---|
| `se/bench/scb/harness/stage2_results.py:68-69` | The full ledgers into `<dest>`. The stage 2 ledger was 787 KB. |
| `se/bench/scb/harness/stage2_results.py:77-78` | `scan_paths.json` (tool-call text) and `open_items.jsonl` (per checkpoint) into `<dest>`. |
| `se/bench/scb/README.md:142` | `quality_program_only.py` writes a per-checkpoint file into `<dest>/analysis/`. |
| `se/bench/scb/README.md:177` | It tells the operator to put `run-data.tar.gz` into the results folder. No script makes it; it was made by hand, as were the `transcripts*.tar.gz`. |

Change:

1. `stage2_results.py:66`: write `<dest>` outside the repository. Copy to the record only `costs.json`, `report-numbers.md` and the `record-table.py` output.
2. `README.md:142`: write the quality file to the raw folder, not to `<dest>/analysis/`.
3. `README.md:177`: remove the sentence. Do not make archives of run data, transcripts or session logs for Git.

This branch still holds about 88 MB of archives under `bench/results/`: `transcripts.tar.gz` (46 MB), `run-data.tar.gz` (30 MB), `transcripts-fault-lost.tar.gz` (8.6 MB) and two smaller ones. Its history was not cleaned.

## Check before a commit

```sh
git diff --cached --name-only | grep -E '\.(tar|tgz|gz|xz|zip|lz4)$' && echo "archive: do not commit"
git diff --cached --name-only | xargs -r ls -l 2>/dev/null | awk '$5 > 1048576 {print "over 1 MB:", $9}'
```

## Raw files removed from the records

Some older notes (`findings.md`, `learnings.md`, `analysis/*.md`) cite raw files that the records no longer hold. Those files are still in commit `57dca48` of `bench-results`.
