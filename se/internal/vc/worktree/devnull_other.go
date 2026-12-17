//go:build !windows

package worktree

// devNull is the system's empty device, as os.DevNull names it: Git's hook path for no hooks.
const devNull = "/dev/null"
