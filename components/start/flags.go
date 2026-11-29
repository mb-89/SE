package start

// detachedFlags are the creation flags of the detached background check on Windows:
// CREATE_NEW_PROCESS_GROUP | CREATE_NO_WINDOW, a console without a window rather than none
// (DETACHED_PROCESS), so each git and gh it runs does not open one of its own.
const detachedFlags = 0x00000200 | 0x08000000
