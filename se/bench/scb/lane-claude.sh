#!/bin/sh
# lane-claude.sh: runs claude with the lane's own /tmp (benchmark stage 2, harness isolation).
# The adapter runs it in place of claude (SCB_CLAUDE). It enters a private mount namespace, binds the lane's folder
# SCB_LANE_TMP over /tmp, and runs claude there: the agent, its tools and SE's hooks see only the lane's /tmp.
# The workspace and HOME must live outside /tmp (the stage 2 driver puts them under the lane's folder).
set -eu
: "${SCB_LANE_TMP:?SCB_LANE_TMP names the lane's /tmp folder}"
mkdir -p "$SCB_LANE_TMP"
exec unshare --mount --propagation private sh -c 'mount --bind "$SCB_LANE_TMP" /tmp && exec claude "$@"' lane-claude "$@"
