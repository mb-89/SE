#!/bin/sh
# lane-claude.sh: runs claude in the job's own view of the file system (benchmark stage 2, harness isolation).
# The adapter runs it in place of claude (SCB_CLAUDE), in the job's workspace. In a private mount namespace:
# - the lane's folder SCB_LANE_TMP is bound over /tmp: the agent, its tools and SE's hooks see only the lane's /tmp;
# - /home/user (the SE repository, the benchmark's problems with their hidden tests, the harness, other jobs) and
#   /root/.claude (the host session's own files) are covered with empty file systems;
# - only the job's workspace (the current folder) and its HOME are bound back, at the same paths.
# The workspace and HOME must live outside /tmp (the stage 2 driver puts them under the lane's folder).
set -eu
: "${SCB_LANE_TMP:?SCB_LANE_TMP names the lane's /tmp folder}"
: "${HOME:?}"
mkdir -p "$SCB_LANE_TMP"
SCB_WS="$(pwd)"
export SCB_WS
exec unshare --mount --propagation private sh -c '
set -eu
mount --bind "$SCB_LANE_TMP" /tmp
mkdir -p /tmp/.lane-keep/ws /tmp/.lane-keep/home
mount --bind "$SCB_WS" /tmp/.lane-keep/ws
mount --bind "$HOME" /tmp/.lane-keep/home
mount -t tmpfs -o mode=755 lane-hidden /home/user
[ -d /root/.claude ] && mount -t tmpfs -o mode=700 lane-hidden /root/.claude
mkdir -p "$SCB_WS" "$HOME"
mount --bind /tmp/.lane-keep/ws "$SCB_WS"
mount --bind /tmp/.lane-keep/home "$HOME"
umount /tmp/.lane-keep/ws /tmp/.lane-keep/home
rmdir /tmp/.lane-keep/ws /tmp/.lane-keep/home /tmp/.lane-keep
cd "$SCB_WS"
exec claude "$@"
' lane-claude "$@"
