# makes the project rig of a team in the current folder: sourced after env.sh, SE on the PATH, and flow/env.sh
[ -d rig ] || { se new rig; cd rig; mkdir -p .flow; cp /tmp/se-play/flow/flow.html .flow/; printf '/github.json\n' >> .gitignore
git remote add origin https://github.com/mb-89/rig.git; git add -A; git commit -qm "the flow of the team"; cd ..; }
export FRONTS_JS=/tmp/se-play/flow/fronts.js GIT_ALLOW_PROTOCOL=file; cd rig
