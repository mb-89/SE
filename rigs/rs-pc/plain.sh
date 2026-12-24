#!/bin/bash
S=/tmp/claude-0/s/696064399085/scratchpad/rs-pc
sed -e '/^touch \$W\/arm/,$d' $S/e2e_aba.sh > $S/plain_head.sh
cat >> $S/plain_head.sh <<'X'
cat > $W/wrap/go <<Y
#!/bin/bash
case " \$* " in *" list "*) echo "list" >> $W/wrap.log;; esac
exec $GO "\$@"
Y
n() { wc -l < $W/wrap.log 2>/dev/null || echo 0; }
echo '// x' >> a/x.go; c "edit 1"; r se push | tail -3; echo "lists so far $(n)"
printf "package a\n\nfunc F() int { return 1 + 0 }\n" > a/x.go; c "edit 2, body only"; r se push | tail -3; echo "lists so far $(n)"
printf "package b\n\nfunc F() int { return 2 }\n" > b/x.go; c "b red"; r se push | grep refused | cut -c1-120; echo "lists so far $(n)"
pid=$(pgrep -f "$S/bin/se-hub"); kill $pid
X
bash $S/plain_head.sh plain
