Provisional VC2.9 #3030: SE checks what agents really do in Git

What the person sees: SE now checks a commit, a merge or a push of an agent at the moment it happens. A forbidden one no longer slips through in other words, and fewer harmless commands are refused. SE also refuses a commit message with a line that only SE itself may write.

Provisional decisions:
- When a repository has its own hooks in Git, SE leaves them and judges only the words of a command; instead of replacing your hooks; why: they are yours; if no: SE replaces them, and its full check works there too

Theme What SE stops and what it warns of: VC2.9
