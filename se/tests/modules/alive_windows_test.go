package modules

import "os"

// alive says whether the process runs: on Windows a process that ended is not found.
func alive(*os.Process) bool { return true }
