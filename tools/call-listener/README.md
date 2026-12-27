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

`se tool call-listener status` says whether it runs, and with which devices. Four notes:

- A virtual cable is the safe way: you hear nothing extra, and nothing echoes.
- With Stereo Mix you hear something extra, and `start` says what to do:
  - The call plays on another device, such as a USB headset: the speaker of the computer plays the call and your voice aloud. A
    microphone beside it hears both again, and that echoes without end. Mute that speaker, or plug something into its jack.
  - The call plays on the same sound card: you hear your own voice there. On headphones it stays there; on a speaker the others
    hear an echo. A USB headset with the speaker muted, or a virtual cable, avoids it.
- With Stereo Mix, `start` ends by itself when your microphone is at its limit for 5 seconds without a pause: that is an echo
  without end. It does not notice a quieter echo, such as one that the call app or the driver of the microphone holds down.
- A stop, a crash or a killed process leaves nothing to repair, for the tool changes no default device and no level.

## Try it on your computer

The tests run in memory on every system. Two of them need a Windows computer with sound, and a way that is ready. In a
clone of SE, in PowerShell:

```
cd tools\call-listener
$env:SE_AUDIO = "1"
go test -count=1 -v -run TestReal .
```
