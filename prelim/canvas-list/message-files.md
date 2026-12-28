# Which files go with which of the three messages

The branch is `provisional/canvas-1-3`. Take the chapters in this order: 1, 2, 3.

| Message | Files |
|---|---|
| CANVAS2 | `se/process/chapters/1-4/ch2.cue`, `se/process/chapters/holds/ch2.cue` |
| CANVAS3 | `se/process/chapters/1-4/ch3.cue`, `se/process/chapters/holds/ch3.cue`, `se/process/chapters1to4_test.go` |
| CANVAS1 | all other files of the branch, with the base |

The test file stands with chapter 3, because it asks all three chapters for the same. Only the three together were tested: after the first or the second commit alone a test can be red.
