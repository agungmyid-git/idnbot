#!/bin/bash
# Metode: sama dengan baseline Python/Node/Bun (notes/baseline-2026-11-23.md)
# startup = spawn -> respons pertama; RSS = VmRSS /proc; 3 pengulangan server, 5 bare.
BIN=./http-min-bin
PORT=18099
echo "=== Go 1.27.4 http-min (3 run) ==="
for i in 1 2 3; do
  START=$(date +%s%N)
  $BIN $PORT & PID=$!
  until curl -s -o /dev/null "http://127.0.0.1:$PORT/"; do sleep 0.005; done
  END=$(date +%s%N)
  STARTUP_MS=$(( (END-START)/1000000 ))
  RSS_IDLE=$(grep VmRSS /proc/$PID/status | awk '{print $2}')
  for j in $(seq 1 20); do curl -s -o /dev/null "http://127.0.0.1:$PORT/"; done
  RSS_20=$(grep VmRSS /proc/$PID/status | awk '{print $2}')
  echo "run $i: startup=${STARTUP_MS}ms rss_idle=${RSS_IDLE}KB rss_20req=${RSS_20}KB"
  kill $PID 2>/dev/null; wait $PID 2>/dev/null
done
echo "=== Go bare startup (5 run) ==="
for i in 1 2 3 4 5; do
  START=$(date +%s%N)
  ./bare-bin >/dev/null
  END=$(date +%s%N)
  echo "run $i: $(( (END-START)/1000000 ))ms"
done
