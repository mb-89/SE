# after env.sh: GitHub is a stand-in for each program of node. It has the projects mb-89/SE and mb-89/rig.
export FLOW_GITHUB=$HOME/github.json GITHUB_JS=/tmp/se-play/flow/github.js CLAUDE_CODE_REMOTE_SESSION_ID=
[ -f $FLOW_GITHUB ] || node $GITHUB_JS new
export NODE_OPTIONS="--require /tmp/se-play/nonet.js --require $GITHUB_JS"
