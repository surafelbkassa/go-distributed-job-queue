#!/usr/bin/env bash
set -euo pipefail

N=${1:-1000}
API=http://localhost:8080
RC="docker compose exec -T redis redis-cli"

docker compose down -v >/dev/null 2>&1 || true
docker compose up -d --build --scale worker=3
sleep 5

echo "enqueueing $N jobs"
seq 1 "$N" | xargs -P 20 -I{} curl -s -X POST "$API/jobs" \
  -H 'Content-Type: application/json' \
  -d '{"type":"email","name":"chaos","payload":"{}","max_attempts":5}' >/dev/null

sleep 3
victim=$(docker compose ps -q worker | head -n1)
echo "killing worker container $victim with SIGKILL"
docker kill "$victim" >/dev/null

echo "waiting for the queue to drain"
for _ in $(seq 1 180); do
  p=$($RC LLEN queue:pending | tr -d '\r')
  r=$($RC ZCARD queue:processing | tr -d '\r')
  d=$($RC ZCARD queue:delayed | tr -d '\r')
  if [ "$p" = 0 ] && [ "$r" = 0 ] && [ "$d" = 0 ]; then break; fi
  sleep 2
done

done_count=$($RC EVAL "local n=0 for _,k in ipairs(redis.call('KEYS','jobs:*')) do if redis.call('HGET',k,'status')=='done' then n=n+1 end end return n" 0 | tr -d '\r')
dead=$($RC LLEN queue:dead | tr -d '\r')
dups=$($RC EVAL "local n=0 local a=redis.call('HGETALL','executions') for i=2,#a,2 do if tonumber(a[i])>1 then n=n+1 end end return n" 0 | tr -d '\r')

echo "enqueued=$N done=$done_count dead=$dead lost=$((N - done_count - dead)) executed_more_than_once=$dups"
[ "$done_count" = "$N" ] && [ "$dead" = 0 ] || { echo "FAILED"; exit 1; }
echo "PASSED"