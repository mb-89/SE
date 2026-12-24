S=/tmp/claude-0/s/696064399085/scratchpad; cd $S/r-yes
MEM="se/internal/land/yes_test.go se/internal/state/person_test.go se/internal/cli/confirm_test.go se/internal/app/handin_test.go se/internal/guard/hook_test.go::TestTheMarkOfTheSessionStays"
REAL="se/cmd/se/door_real_test.go se/internal/io/programs/real_args_test.go::TestRealAboveFindsTheMarkThatALineTookAway"
go() { r=$1; t=$2; shift 2; echo "##### faults: $*"; [ -n "$*" ] && python3 $S/rs-yes/fault.py "$@"; (cd se && go vet ./internal/state ./internal/land ./internal/cli ./internal/app ./internal/io/programs 2>&1 | head -5); bash $S/rs-yes/ft.sh $S/rs-yes/ft.out "$r" $t; grep -a "FAIL\|refused\|passed\|failed" $S/rs-yes/ft.out | head -12; git checkout -q -- se; }
eval "$(declare -f go | sed 's/^go /vet_go /;s/ go vet/ command go vet/')"
vet_go "" "$MEM"
vet_go "" "$MEM" F3 F7 F4
vet_go "" "$MEM" F5
vet_go "" "$MEM" F2 F6
vet_go 1 "$REAL" F1
vet_go 1 "$REAL" F8
vet_go 1 "$REAL" F9
echo ALLDONE
