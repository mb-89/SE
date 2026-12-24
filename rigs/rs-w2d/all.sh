for v in old new; do for s in "$@"; do sc=${s%%:*}; m=${s##*:}; ./bg.sh sweep.py sw.$sc.$m.$v $v $sc $m; done; done
