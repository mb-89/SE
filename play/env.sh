# a clean machine for one player: PLAYER=<name>; . /tmp/se-play/env.sh
for v in $(env | cut -d= -f1 | grep -E '^(SE_|XDG_|GIT_|GITHUB_|CLAUDE|ACTIONS_|RUNNER_)|^(CI|GH_TOKEN|GOFLAGS)$'); do unset $v; done
export HOME=/tmp/se-play/$PLAYER; mkdir -p $HOME/run $HOME/state $HOME/cache $HOME/config; chmod 700 $HOME/run
export XDG_STATE_HOME=$HOME/state XDG_CACHE_HOME=$HOME/cache XDG_CONFIG_HOME=$HOME/config XDG_RUNTIME_DIR=$HOME/run GOPATH=/root/go GOCACHE=/root/.cache/go-build GOMODCACHE=/root/go/pkg/mod
export PATH=/tmp/se-play/bin:/nix/var/nix/profiles/default/bin:/root/.local/bin:/root/.cargo/bin:/usr/local/go/bin:/opt/node22/bin:/opt/maven/bin:/opt/gradle/bin:/opt/rbenv/bin:/root/.bun/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
[ -f $HOME/.gitconfig ] || { git config --global user.name "Kim Test"; git config --global user.email kim@example.com; }
cd $HOME
[ ! -f $HOME/.bashrc ] || . $HOME/.bashrc
# no network but this machine: the proxy stands for none, so api.github.com and all others are refused, whoever asks
for v in $(env | cut -d= -f1 | grep -iE '_proxy$|^proxy|TOKEN$|^AWS_|^CLOUDSDK_|_PROXY_'); do unset $v; done
export HTTPS_PROXY=http://127.0.0.1:9 HTTP_PROXY=http://127.0.0.1:9 ALL_PROXY=http://127.0.0.1:9 https_proxy=http://127.0.0.1:9 http_proxy=http://127.0.0.1:9 NO_PROXY=localhost,127.0.0.1,::1 no_proxy=localhost,127.0.0.1,::1
export GOPROXY=off GOTOOLCHAIN=local NODE_OPTIONS="--require /tmp/se-play/nonet.js"
# obs is on this machine, as SE says how to get it
export PATH=/tmp/obsx/bin:$PATH SE_OBS_STYLE=/tmp/obsx/style
