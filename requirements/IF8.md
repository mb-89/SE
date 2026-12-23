---
id: IF8
title: Teams calls
template: requirement
status: done
statement: 'SE shall meet a call only at the audio devices (F60):'
kind: interface
phases: [5a]
facets:
  - letter: a
    name: Audio
    text: speech that people can understand; 16-bit is enough, music quality is not needed.
    verification:
      methods: [demonstration]
      pass: 'Demonstration: the dictation of a test call can be understood'
  - letter: b
    name: Both sides
    text: |-
      the person's microphone and the call's playback, mixed into one recording device.
      As defined in chapter 6.1.
    verification:
      methods: [demonstration]
      pass: 'Demonstration: both sides arrive in the dictation'
why: Feedback from a call reaches the work
traces: [UC17]
adds: Speech quality, and both sides in one device
---
