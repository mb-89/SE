# Call listener

Your dictation app hears both sides of a call with it, so an agent can follow the call. It runs on Windows. It writes no
file, sends nothing and changes no audio setting. The computer needs one way that brings what it plays into a recording
device:

| Way | What it is |
|---|---|
| Stereo Mix | A recording device of many sound cards. Windows has it switched off at first. |
| Virtual cable | A driver with a recording device and a playback device, such as VB-CABLE. Your IT can install it. |
| Loop cable | A cable from the headphone output to the line input. |

`se tool call-listener check` says which way your computer has, and what to do for each of the others. It needs no
administrator rights.

## In a call

1. `se tool call-listener start`. It names the recording device to select, and the two devices that it listens to.
2. Select that device as the microphone in your dictation app. Your call app keeps its own microphone and speaker.
3. Tell the others on the call that an agent follows it.
4. After the call: `se tool call-listener stop`, or press Ctrl+C.

`start` takes the devices that Windows uses for calls. Name others with a part of their names:

```shell
se tool call-listener start --mic headset --call headset --into "cable input"
```

`se tool call-listener status` says whether it runs, and with which devices. Three notes:

- A virtual cable is the safe way: you hear nothing extra, and nothing echoes.
- With Stereo Mix you hear something extra, and `start` says what to do:
  - The call plays on another device, such as a USB headset: the speaker of the computer plays the call and your voice aloud. A
    microphone beside it hears both again, and that echoes without end. Mute that speaker, or plug something into its jack.
  - The call plays on the same sound card: you hear your own voice there. On headphones it stays there; on a speaker the others
    hear an echo. A USB headset with the speaker muted, or a virtual cable, avoids it.
- A stop, a crash or a killed process leaves nothing to repair, for the tool changes no default device and no level.

## From VS Code

`se tool call-listener tasks` prints three tasks: start, stop and check. Open the command "Tasks: Open User Tasks" of the
editor and put them in. Then "Tasks: Run Task" runs them from any folder.

## After the call

`se tool call-listener map <items.json> <transcript.txt>` gives each open comment what was said of it, and a draft of the
answer. The items are a list such as `[{"id": "RC1", "text": "Why a queue?"}]`. The transcript is what the dictation app
wrote. Keep both files outside your project, such as in a folder `calls` of your home folder: they hold what people said, and a
file in the project can go to GitHub with your work.

A passage that names two comments goes to the last one, and `also` names the others. The draft is the last passage of a
comment that is no question and has three words or more; a shorter answer such as "Red." stands in the passages. This word runs
on every system. An agent words the answers from it, and works in only those that you confirm.

## Try it on your computer

The tests run in memory on every system. Two of them need a Windows computer with sound, and a way that is ready. In a
clone of SE, set the variable `SE_AUDIO` to 1 and run `se test tools/call-listener`.
