Provisional TL2.2 #2627: Your dictation app hears everybody in a call

What the person sees: A new Windows tool lets your dictation app hear everybody in a call, not only you. You start it with "se tool call-listener start". It has never run on a Windows computer with sound, so only you can try that.

Provisional decisions:
- The tool is new code that agents wrote, and the part that finds your sound devices (#2626) comes along though it has no yes yet; instead of the file call-listener.zip that you have yourself, and of waiting for a yes to that part first; why: the new code is ready and needs nothing from you, and it does not work without that part; if no: you attach your file, and it takes the place of the new code; or both parts go out until that part has your yes
- The tool ends by itself after five seconds of a loud echo, and says why; instead of your text, where only you start and stop it; why: such an echo gets louder until your microphone stays at its limit; an agent chose the five seconds, and no computer with sound has tried them; if no: it warns you and goes on

Theme Installing SE and its side tools: TL2.2
