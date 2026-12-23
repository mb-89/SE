#!/bin/bash
# run.sh <label> <obs copy> <pytest arguments>...: obs's tests in one process; CPU of the whole tree, and the tests' own answer
L=$1; D=$2; shift 2
O=${O:-./logs}; mkdir -p $O
cd $D || exit 1
export UV_NO_SYNC=1 PYTHONDONTWRITEBYTECODE=
TIMEFORMAT="$L wall %R user %U sys %S"
{ time timeout 900 .venv/bin/python -m pytest -q -n0 -p no:cacheprovider "$@" > $O/$L.log 2>&1; } 2>> $O/times.txt
tail -1 $O/$L.log >> $O/times.txt
