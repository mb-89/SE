for i in $(seq 1 57); do pgrep -f 'zz_qn_test.go::TestZZ' >/dev/null || break; sleep 10; done
cut -c1-1500 /tmp/claude-0/s/696064399085/scratchpad/rs-qn/run2.txt | grep -v "suspect\|written for\|the text now\|use case" | head -150
