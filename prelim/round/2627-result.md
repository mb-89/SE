---
id: TL2.2
template: work-item
kind: feature
element: Call listener
serves: ["F60.a", "F60.c", "IF8.b", "IF8.a"]
blocked_by: ["#2626"]
where: ["tools/call-listener/ (new)", se/internal/cli/module.yaml, se/internal/resolve/, se/tests/stories/, ch6/i2/]
refs: ["stories/story-15-share-for-review-and-discuss-in-a-call.md", "#2626: the frame of the tool, its routes and the word check", "#2628: the editor tasks call start and stop"]
guidance: [work agent, Go code, RULES.md, PRINCIPLES.md]
design_api: true
design_trivial: false
implementation_api: false
implementation_trivial: false
estimate_min: 240
template_version: 2
---

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-20 | Initial version |  | Moved into the work item template |
| v2 | 2026-12-21 | Fix |  | Checks tied to their verification |
| v3 | 2026-12-21 | Fix |  | Evidence split: met and missing |
| v4 | 2026-12-22 | Design |  | Design written |
| v5 | 2026-12-22 | Design | session:session_01HPuFoJJtg1f3XuzLBcnzPz | Written anew for Windows |
| v6 | 2026-12-24 | Design | agent | Text follows the built code |
| v7 | 2026-12-27 | Design | agent | No full test run needed |
| v8 | 2026-12-27 | Fix | | The opening is written anew. |
| v9 | 2026-12-27 | Build | agent | Joined with the newest SE, and ends at a loud echo. |

# TL2.2 Call microphone

## Overview

**What it is.** A Windows tool that lets your dictation app hear everybody in a call, not only you. So an agent can follow.

**What changes for you.**

- One command starts it, and names the microphone to select in that app.
- Without a virtual cable, a driver you install once, your speaker can echo without end. New: the tool ends by itself at a loud one.

**What you decide.** It has never run on a Windows computer with sound: nobody but you can try that. A yes puts it in untried, with the frame of the tool (#2626), which is not in yet. It does nothing until you start it. Or try it first: the Design has four steps.

Outcome: dictation hears both sides of a call through one microphone device.

| ID | Question | Met | ! | Evidence |
|---|---|---|---|---|
| O1 | Is it one thing? | yes | | "Dictation hears both sides through one recording device." |
| O2 | Which checks show it is done? | yes | | F60.a, IF8.b: both sides are in the recording. F60.c: every setting is as before, also after a crash. IF8.a: in a test call people understand the text. The tests stand in the Design. |
| O3 | Do the run flags follow the criteria? | yes | | The last checks need your Windows computer with sound. It is not trivial: live sound with two clocks. |

Bottom line: one recording device carries both sides of a call, and no audio setting changes.

## Design

The work is built on the branch `provisional/calls-in-order-3`, between #2626 and #2628. With #2626 it goes on today's `main`.
The repairs of 24 December are in it. This part ends at 77105aad3, or at a newer commit that a comment here names.

### What the person sees

- **Start:** type `se tool call-listener start` before a call. It names one recording device that carries both sides, and the person selects it in the dictation app. An example of its answer:

  ```
  Select "CABLE Output (VB-Audio Virtual Cable)" as the microphone in your dictation app.
  It hears you at "Headset (USB Audio)" and the others at "Headphones (USB Audio)".
  It runs until you press Ctrl+C or run se tool call-listener stop.
  Tell the others on the call that an agent follows it.
  ```

- **Stop:** run `se tool call-listener stop`, press Ctrl+C or close the window.
- **Status:** `se tool call-listener status` says whether it runs, and with which devices.
- **The settings stay.** The tool changes no default device and no volume. After a stop or a crash nothing needs a repair.
- **The call app keeps its microphone and its speaker.** The person selects the new device only in the dictation app.
- **With a virtual cable you hear nothing extra.**
- **With Stereo Mix you hear something extra.** Stereo Mix is a recording device of many sound cards. `start` says which of two cases it is, and what to do:
  - The call plays on another device, such as a USB headset: the speaker of your computer plays the call and your own voice aloud. A microphone beside it hears both again, and that echoes without end. Plug something into the headphone jack, or mute that speaker.
  - The call plays on the same sound card: you hear your own voice, on the device where you hear the call. On headphones it stays there. On a speaker the microphone hears it again, and the others hear an echo. `start` warns of it.
  - A virtual cable avoids all of this. So does a USB headset when the speaker of your computer is muted.
- **When Windows blocks something**, the tool says what, and what to do.
- **No sound is stored or sent.**

### What the person tries on Windows

The code has not run on a Windows computer with sound. The person tries the result before it goes in. It comes with the name of its branch. There are four steps, in PowerShell. The installed SE stays as it is.

1. Get this SE into a folder of its own. The last line builds it there, and does not change the installed SE:

   ```
   git clone -b provisional/2627-now https://github.com/mb-89/SE.git se-call
   cd se-call
   .\RUNME.cmd setup list
   ```

   When it says `installing Go`, open a new PowerShell window in this folder for the next steps. The old window does not find Go.

2. Run `.\.build\se tool call-listener check`. One way is ready.
3. Run the two sound tests. The commands stand under Tests.
4. Make a test call. Run `.\.build\se tool call-listener start` and select its device in the dictation app. Speak in turns with somebody, best about made-up comments. Both sides arrive as text that you understand. Press Ctrl+C at the end.
   Keep the text outside each project. When it is about made-up comments, #2628 can use it for its test.

Then delete the folder `se-call`.

### How the sound goes

#2626 finds a way: a virtual cable, Stereo Mix or a loop cable. In each of them, what the tool plays on one playback device
comes in on one recording device. So the tool installs no driver. It opens three streams in shared mode, so other apps keep
their devices:

1. The near side: it records the microphone.
2. The far side: it records what the playback device of the call plays. Windows calls this loopback.
3. Out: it plays the mix of both on the playback device of the way.

The sound has 48,000 frames a second, 16 bits and two channels. Windows converts for a device that has another form.

**Stereo Mix has two cases.** It records all that its sound card plays.

- The call plays on another device, such as a USB headset. The tool plays both sides on the sound card, and its speaker plays
  them aloud. `start` warns of the echo without end, and says how to stop it.
- The call plays on the same sound card. The others are in the recording device already, so the tool plays only your side. It
  plays it on the device where you hear the call, such as headphones, and on no other speaker. `start` says that you hear your own voice, and warns of
  the echo on a speaker. It names a headset on another card or a virtual cable as the way out.

**The two sides stay together** (`queue` and `mix` in `tee.go`):

- A side that is silent sends nothing. The tool fills in silence.
- Two devices have two clocks, and one side slowly gets ahead. With more than 100 ms or less than 30 ms waiting, that side
  plays a hundredth faster or slower.
- When more than 200 ms wait, only the newest 60 ms stay.
- Two loud voices at once stay on the scale: above three quarters of it, the sum grows five times slower.

### The words

`start [--mic <name>] [--call <name>] [--into <name>]`. Each name is a part of the name of a device.

1. It finds the way (`route`). A ready virtual cable comes before Stereo Mix, because it makes no sound. A way is ready when its playback device is on too, so half
   a cable gives way to a whole one, or to Stereo Mix.
2. The microphone and the speaker of the call are those that Windows uses for calls. `--mic` and `--call` name others.
3. `--into` names the playback device of the way, and `end` finds the recording device that belongs to it: the other end of the same virtual cable, or
   Stereo Mix of the same sound card. With two virtual cables, `--into` picks one of them, and `start` names its recording device.
   Without `--into`, `pair` takes a playback device of the same sound card or cable, and a digital output last.
4. A loop cable needs `--into`. `start` then says to select the input where the cable ends. One case differs: Stereo Mix of the same sound
   card is on. Then `start` names Stereo Mix, which records that card anyway.
   In a language that SE does not know, it takes Stereo Mix for a loop cable too. That works only when the call plays on another card. So `check` (#2626) advises a virtual cable then.
5. It opens the streams, prints the lines of the example, and runs.
6. It says when the recording device is muted or at zero, and where to change that. For a virtual cable it looks at the playback
   device too. It says nothing about a muted speaker beside Stereo Mix, because that is wanted.
7. With a loop cable it cannot know the input, and it does not look at the output. You check both levels yourself.

`stop` asks the running one to end, and waits up to 5 seconds. With none running it says `not running`, exit 0.
`status` prints `running: ...` with the devices, or `stopped`. Exit 0.

`start`, `stop` and `status` find each other by a named event and a named block of memory of Windows. Neither is a file or a
network connection. Windows removes both with the process, also after a kill.

### What it refuses

Each refusal is one line with its remedy, and exit 2:

- `call-listener.no-route`: no way is ready, no playback device that is on belongs to it, or the other end of the cable that `--into` names is off.
- `call-listener.unknown-device`: a name fits no device or more than one, or Windows names none for calls.
- `call-listener.loop`: the tool would hear itself without end. One case is `--into` and `--mic` of the same cable, also with two virtual cables. Another is a call that plays into the cable.
- `call-listener.device-refused`: Windows denies the microphone, or another app holds the device alone.
- `call-listener.device-lost`: a device went away, also during the call.
- `call-listener.runs`: a second `start`.
- `call-listener.does-not-stop`: the running one did not end in 5 seconds.

`call-listener.not-built` of #2626 goes.

### The files

- In `tools/call-listener/`: `tee.go` (new) has the parts that need no Windows: `plan`, `route`, `end`, `pair`, `mix`, `queue`, `play`.
- `tee_windows.go` (new) has the streams. `station_windows.go` (new) has the event and the memory.
- `listener.go`, `main.go`, `routes.go`, `com_windows.go`, `devices_other.go`, `listener_test.go` and `README.md` of #2626 change.
- `se/internal/cli/module.yaml` offers `tool call-listener start`, `stop` and `status`. The list `commands.golden` follows.
- The line "se tool call-listener" leaves the list of missing commands in `se/internal/resolve/stories_test.go`.
- `se/tests/stories/smoke_test.go`: the smoke test calls `start`, `stop` and `status` too. On Linux each answers `call-listener.unsupported-system`.
- The README of the tool has both cases with Stereo Mix, the echo without end, and the advice: a virtual cable, or a USB headset with the speaker muted.
- The plan: IF8.a moved from TL2.1 to TL2.2 in `ch6/i2/packages.yaml`, `packages.md` and `verification.md` there. The page `packages.md` was corrected by hand, because its script `cut64.py` stops with an error on `main`.

### What is left before it goes in

- The tests that this part touches run on `main`, chosen by `se test`, and those of the tool. No full run of SE is needed: that is your word of 27 December, as the dispatcher passed it on. So far the tests of the packages that the repairs touch are green.
- A reader looks at the result a last time.
- The person tries it on a real Windows computer with sound, as above, or says yes without it (CH9).

### Tests

In memory, on every system. `se test` runs them, and so does the battery of a release, with the step of #2626:

- `tee_test.go`: `TestMixHoldsBoth` (both sides are in the mix: F60.a, IF8.b), `TestTheMixKeepsSpeech` (tones from 300 to 3,400 Hz, the range of a telephone, come out within 1 dB: IF8.a), `TestLateSideIsSilence`, `TestClocksDriftApart` (a call of ten minutes), `TestLateSoundGoes`,
  `TestLoudVoicesStayOnTheScale`, `TestPairByCard` (with German names), `TestPlan` (choices of devices and refusals) and `TestRefusalsOfADevice`.
- New with the repairs, in the same file: `TestTwoCables` (`--into` picks one, and the same cable as the microphone is refused), `TestAHalfCableIsNoWay` and
  `TestYourVoiceStaysInTheHeadphones` (also the warning of the echo).
- `listener_test.go`: `TestACall` (a whole call in memory: start, status, a second start, stop; F60.a), `TestStereoMixAndALostDevice`,
  `TestErrors` and `TestSetsNothing` (no code names a call that sets a default or a level: F60.c). Windows knows a function by its number, so this test also holds each number that the tool may call: a wrong one, such as one that sets a volume, fails. `TestWritesAndSendsNothing` of #2626 covers the new files too.

On a Windows computer with sound (`real_windows_test.go`):

- `TestRealBothSides` plays a tone as the call and finds it in the recording device (F60.a, IF8.b). It does not judge your voice: it only prints
  how loud the recording is. The test call shows your side.
- `TestRealAfterStopAndKill` reads every default, level and mute: before, during, after a stop and after a kill. All are as before
  (F60.c).

You run them in PowerShell, in the folder `se-call` of the first step:

```
cd tools\call-listener
$env:SE_AUDIO = "1"
go test -count=1 -v -run TestReal .
cd ..\..
```

Without the variable both tests say why they do not run.

In the test call both sides arrive, and people understand the text (F60.a, IF8.a, IF8.b).

| ID | Question | Met | ! | Evidence |
|---|---|---|---|---|
| D1 | Are all interfaces named? | yes | | The words `start`, `stop` and `status` with their options, lines, error IDs and exit codes. The named event and the named memory. From #2626: `run`, `check` and the error line. Outside: Core Audio of Windows. |
| D2 | Does it change a contract? | no | | It fills two words that #2626 leaves open, and adds `status`. #2628 calls `start` and `stop` as they are here. |
| D3 | Which traps could sink the implementation? | yes | | (1) A device that is recorded and played into gives an echo without end: `plan` refuses it. With a loop cable it cannot see this, so the person must not take the input of the cable as `--mic`. (2) With Stereo Mix the echo can go through the air, from the speaker to the microphone, and it has no end. The tool cannot see that. `start` warns of it and says how to avoid it. The advice is a virtual cable, or a USB headset with the speaker muted. On some sound cards a muted speaker also silences Stereo Mix; then the headphone jack is the way. (3) Loopback sends nothing while nobody speaks: silence fills in. (4) Two clocks drift apart: a side plays a little faster or slower. (5) Windows lowers other sounds for a stream that says it is for calls: the tool opens plain streams. (6) An app holds a device alone, or Windows denies the microphone: refused with the remedy. (7) A killed `se` can leave the tool running: `stop` still finds it by its event. (8) Code for Windows breaks the build on Linux: build tags and a stand-in. (9) Open: a tool that you started as administrator may not stop from a normal window. By reading the code, `stop` there says `not running`. Only a real Windows can show it. Ctrl+C in its own window ends it, and the tool needs no administrator rights. |
| D4 | Will the implementation be trivial? | no | | Live sound with two clocks, on a system that only the person has. |
| D5 | Can the implementation run in an API session? | no | | The code and the tests in memory can. The two sound tests and the test call need the person's Windows computer. |
| D7 | Does the module state only things about itself? | yes | | The tool states its words, its files and the devices it opens. It names the call app and the dictation app only as users of devices. Its help entries stand in the manifest of the command line, where a side tool declares its commands. |

### For the builder

- The goal: the dictation app hears the person and the others in a call, so an agent can follow it. Today a dictation app listens to one microphone. With a headset it hears the person, and not the others.
- The advice is a virtual cable, a driver that the person installs once. With Stereo Mix the echo has no end; the way out there is a USB headset, with the speaker of the computer muted.
- After the yes: an agent brings the built tool into SE, after TL2.1 (#2626). The person can try it on Windows before it goes in, for nobody could yet. Without that their yes to the result still counts (CH9).
- OP1, what the row leaves out: the person's file was tested on their computer. Only they have it, and it is in no branch. The new code is finished, and has not run on a computer with sound. What the person types and sees is the same with both. With the new code they do nothing until the test call. With their file, they attach it here, and an agent puts its sound code into the Windows files of the tool, without what sets a default or a level. The answer counts for #2626 and #2628 too.
- CH1: Windows, inside the frame of #2626. Instead of: A tool for the sound server of Linux. Why: The call listener is for Windows only (Story 15).
- CH2: Change no default and no level. Instead of: It changes them, writes them down and restores them after a crash. Why: What never changes needs no repair (F60.c), and the tool may store nothing (F60.d).
- CH3: The person selects the device in the dictation app. Instead of: The tool makes it the default microphone. Why: Story 15 says so. As the default, the call app could send the others their own voices.
- CH4: `start` stays in the foreground: in the window where you started it. Instead of: A program in the background. Why: You see that it runs. #2628 starts it from the editor.
- CH5: IF8.a is shown here. Instead of: In #2626, as the plan had it. Why: Only this issue makes sound.
- CH6: A side that gets ahead plays a hundredth faster. Instead of: A part of the sound is dropped. Why: A dropped part loses a word.
- CH7: A call on the sound card of Stereo Mix works. `start` says that you hear your own voice, and warns of the echo on a speaker. Instead of: A refusal. Why: It needs no second device and no virtual cable.
- CH8: You try the result from a folder of its own. Instead of: You install it over your SE. Why: Your SE stays as it is, and nothing must go back.
- CH9: You can say yes to the result without the test call. An agent then opens an issue for it. Instead of: The tool waits until you had a call. Why: It does nothing until you start it, and #2628 waits for it. An open test then has a place to go.
- Out of the front matter, for the tool reads neither: group TL2, in TL2.1.
- Version v1 (2026-12-20) in full: Moved into the work item template (RUN3).
- Version v2 (2026-12-21) in full: O2 ties each check to its 6.5 verification sentence, or writes a new one.
- Version v3 (2026-12-21) in full: O1 evidence split into Met and Missing.
- Version v4 (2026-12-22) in full: Design written: interface, journal, a watching process, restore rules and checks.
- Version v5 (2026-12-22) in full: Written anew for Windows inside the frame of #2626; the tool changes no audio setting, so it has none to restore.
- Version v6 (2026-12-24) in full: The text now says what the built code does. The sound part is written new, with no library. OP1 has a new proposal. The test call has its steps. It also names the echo with Stereo Mix, and it follows the repairs of 24 December, which are built.
- Version v7 (2026-12-27) in full: No full run of SE comes before it goes in. GitHub's check is to run no tests for a change any more (your word of 27 December, as the dispatcher passed it on, C13). The old trap on the branch `claude/overhaul-tests` is gone, for `se tool` is in `main`. The rest is as before. OP1 stays the one question for all three issues of the tool.

### Choices

None.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
|---|---|---|---|---|---|---|
| OP1 | The new code or your own `call-listener.zip`? | Yours ran on your computer; the new code never ran with sound. | decision | `new code` or `your file`: the new code needs nothing now; your file you attach here. | The new code. | Built as `new code`, ahead of the yes |

Bottom line: three streams mix both sides into the device that #2626 finds; no setting is touched, so none must come back.

## Implementation

**What it is.** A Windows tool that lets your dictation app hear everybody in a call, not only you. So an agent can follow.

**What changes for you.**

- One command starts it, and names the microphone to select in that app.
- Without a virtual cable, a driver you install once, your speaker can echo without end. New: the tool ends by itself at a loud one.

**What you decide.** It has never run on a Windows computer with sound: nobody but you can try that. A yes puts it in untried, with the frame of the tool (#2626), which is not in yet. It does nothing until you start it. Or try it first: the Design has four steps.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? | no | ! | It has run in tests in memory only. On Linux the commands answer that the system does not fit. |

**What was checked.**

- 22 of 22 tests of the tool pass, on Linux. The check and the build for Windows pass there too.
- 1406 tests of SE by impact, in runs of 380: 1271 passed, 134 not run (a missing program, Windows, or a run that costs money), 1 failed at a time limit of its own. That one, `TestNoStartHidesARule`, passes alone. After them only files of the tool changed.
- The three smoke tests with the built program pass: on Linux each command of the tool answers that the system does not fit.
- A second agent compared the calls to Windows with public headers and Microsoft's pages, and found no wrong one.
- Seen red first: the end at an echo, with a speaker and a microphone that hear each other in memory.
- Not run: `TestRealBothSides`, `TestRealAfterStopAndKill` and the test call. They need Windows with sound.

### Choices

None.

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |
| DV1 | The frame of the tool (#2626) comes along on this branch. | It is not in `main` yet, and this part does not work without it. Whoever puts this in puts both in. |
| DV2 | The tool ends by itself when the microphone is at its limit for 5 seconds without a pause, only with Stereo Mix (`call-listener.loop`, exit 2). The Design says that it cannot see an echo through the air. | An echo without end drives the microphone to its limit and holds it there. A voice is quiet between two syllables. So the loud case can be seen, with about 40 lines. |
| DV3 | The step that tests the tool stands in `battery.yml`, not in `check.yml`. | GitHub's check of a change runs no tests any more (C13). |
| DV4 | The README of the tool names the commands of the two sound tests. | Its old line, `se test tools/call-listener`, runs no test. |

**Sentences of the text that the build shows as not quite true.**

- "The tool cannot see that" (D3, trap 2, the echo through the air): it sees a loud one now. It does not see a quieter one, such as an echo that the call app or the driver of the microphone holds down.
- "It runs until you press Ctrl+C or run ... stop", which `start` prints too: or until it hears a loud echo without end.
- "`call-listener.loop`: the tool would hear itself without end": it ends a running call now too, not only a start.
- "It plays it on the device where you hear the call, such as headphones, and on no other speaker": not with `--into`. When you name the speaker of the same sound card there, your voice comes out of that speaker. `start` warns, but does not say that it is another device.
- "This part ends at 77105aad3": it ends at the newest commit of this branch.
- "a tool that you started as administrator may not stop from a normal window" (D3, trap 9): by reading the code, a second `start` there gives a wrong remedy too, to sign out of Windows.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

### For the builder

- The limit of 5 seconds is a guess: no real echo was recorded. A try with Stereo Mix and an open speaker, at a low volume, shows whether it is right. `howls` and `knee` in `tee.go` hold it.
- With a yes and no try, an agent opens an issue for the test call (CH9).
- When the branch goes in, step 1 of "What the person tries" needs the new name of the branch, or `main`.
- The end at an echo works only with Stereo Mix, for only there the tool plays aloud. A microphone whose limit lies below three quarters of the scale never reaches it.
- On Windows for ARM, one report on Microsoft's question page says that recording what a device plays gives nothing. Then the others are missing, and the tool does not say so.

Bottom line: the tool is whole and joined with the newest SE; only a Windows computer with sound can show that it works.

## Field report

| ID | Question | ! | Answer |
| --- | --- | --- | --- |
| F1 | Where did your time go? |  | Work: one join with one conflict, and the end at an echo. Overhead: 1400 tests of SE by impact, for a tool that stands beside it. |
| F2 | What did you decide without a person, and how sure are you? |  | DV1 high. DV2 medium: the limit is a guess. DV3 high. |
| F3 | Was the autonomy right for this package? |  | Yes for the code. The sound is the person's. |
| F4 | What went badly, each with its moment in the log? |  | The first form of the end at an echo could stop a loud speaker in the middle of a sentence. A second reader found it. |
| F5 | What took the longest, and why? |  | The tests by impact: the manifest of the command line touches half of SE. |
| F6 | Which tool did you wish for, and where does it belong? |  | A Windows machine with a virtual cable in the battery: both sound tests could run there. |
| F7 | Which rule, prompt or tool made a bad output, and what change stops it? |  | The text said that the echo cannot be seen, and nobody asked how it sounds. |
| F8 | Start, stop, keep, more, less. |  | Keep: the parts that need no Windows stand in a file of their own. |
| F9 | Anything else? |  | None. |

Bottom line: the join was easy; what is left needs ears.
