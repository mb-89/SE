# sh walk-shell.sh <folder with se and se-hook>: the shell of the agent finds se. The hook of a session start writes the way to it into the file
# that CLAUDE_ENV_FILE names; a fresh shell with no se on its PATH reads that file, as the harness does before each call. Ends with 1 when broken.
set -e
W=$(mktemp -d); mkdir -p "$W/my home/.se/bin" "$W/hub"; cp "$1/se" "$1/se-hook" "$W/my home/.se/bin/"
export HOME="$W/my home" SE_HUB_DIR="$W/hub" SE_HUB_IDLE=3s XDG_STATE_HOME="$W/state"
git config --global user.name t; git config --global user.email t@example.invalid; git config --global init.defaultBranch main
cd "$W"; "$HOME/.se/bin/se" new demo > /dev/null; cd demo; F="$W/env file.sh"; printf 'export OTHER=1\n' > "$F"
printf '{"session_id":"s-1","cwd":"%s","hook_event_name":"SessionStart","source":"startup"}' "$PWD" |
  CLAUDE_ENV_FILE="$F" "$HOME/.se/bin/se-hook" --harness claude > /dev/null
printf '. "$1"\n[ "$OTHER" = 1 ] || echo "BROKEN: the hook lost a line of the file"\ncommand -v git > /dev/null || echo "BROKEN: the PATH of before is gone"\nse version || echo "BROKEN: no se"\n' > "$W/in.sh"
said=$(env -i HOME="$HOME" PATH=/usr/bin:/bin sh "$W/in.sh" "$F" 2>&1); echo "$said"
case $said in *BROKEN*) exit 1 ;; esac
