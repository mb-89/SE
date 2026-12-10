# Spike: a Git remote that is code, not files (10 Dec 2026)

Research evidence for [git-research.md](../../git-research.md), section "A remote that is code". Not product code.

Git starts a program named `git-remote-<scheme>` for a URL `<scheme>::<address>` (gitremote-helpers(7)). Here the helper is the same binary as a hub process, picked by its name. It talks to the hub over a Unix socket. The hub keeps the remote's state in memory only.

- `snapshot/`: the hub keeps files per ref. The helper speaks the `import` and `export` capabilities (fast-import streams). One ref, `refs/heads/findings`, is computed by the hub when it is read. Commit IDs differ between clones.
- `faithful/`: the hub keeps real Git objects in memory (go-git, `storage/memory`, `transport/server`). The helper answers `connect` and pipes Git's own protocol to the hub. Commit IDs are the same everywhere.

To run (Go 1.26, Git 2.43):

    go build -o faithful-bin ./faithful && mkdir -p bin && ln -sf "$PWD/faithful-bin" bin/git-remote-memgit
    ./faithful-bin hub /tmp/hub.sock &
    PATH="$PWD/bin:$PATH" git -c push.negotiate=false push memgit::/tmp/hub.sock main

The snapshot variant is the same, with `snapshot`, `git-remote-mem` and `mem::`.
