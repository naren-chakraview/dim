#!/bin/bash

# R16, cluster half: each instance exports its own OpenLineage events, under its own namespace.
#
# Preconditions:
#   docker compose -f docker-compose.cluster.yml up -d --build
#
# Usage:
#   bash test-cluster-openlineage.sh
#
# Each instance is sent its own order (different order IDs, so deduplication does not drop either one).
# Then each instance's namespace in Marquez must hold runs of the process-orders job. The namespace is the
# instance's DIMD_INSTANCE_ID (instance-1, instance-2), so a run in one namespace came from that instance.

set -u

INSTANCE_1_HOST="localhost:8080"
INSTANCE_2_HOST="localhost:8082"
MARQUEZ_URL="${MARQUEZ_URL:-http://localhost:5001}"
JOB="process-orders"
WAIT_SECONDS=30

ts=$(date +%s)
ORDER_1="ORD-OL-1-${ts}"
ORDER_2="ORD-OL-2-${ts}"

# Count the runs of the job in a namespace. Prints 0 when Marquez has no such namespace yet.
runs_in() {
  local ns="$1"
  curl -s --max-time 5 "${MARQUEZ_URL}/api/v1/namespaces/${ns}/jobs/${JOB}/runs" \
    | python3 -c 'import json,sys
try:
    print(len(json.load(sys.stdin).get("runs", [])))
except Exception:
    print(0)'
}

send() {
  local host="$1" order="$2"
  # X-Route names the route. Without it, a single-route message carries no route name, and OpenLineage
  # has no route to attribute the run to.
  curl -s --max-time 5 -o /dev/null -w "%{http_code}" -X POST "http://${host}/ingest" \
    -H "Content-Type: application/json" -H "X-Route: process-orders" \
    -d "{\"order_id\": \"${order}\", \"customer\": \"OpenLineage check\", \"amount\": 10.00}"
}

echo "Sending one order to each instance..."
code1=$(send "$INSTANCE_1_HOST" "$ORDER_1")
code2=$(send "$INSTANCE_2_HOST" "$ORDER_2")
echo "  instance-1: HTTP ${code1}   instance-2: HTTP ${code2}"
if [[ "$code1" != 2* ]] || [[ "$code2" != 2* ]]; then  # 202 Accepted is success
  echo "FAIL: an instance did not accept its order"
  exit 1
fi

echo "Waiting up to ${WAIT_SECONDS}s for both namespaces to show runs in Marquez..."
ok=0
for _ in $(seq 1 "$WAIT_SECONDS"); do
  n1=$(runs_in instance-1)
  n2=$(runs_in instance-2)
  if [ "$n1" -ge 1 ] && [ "$n2" -ge 1 ]; then ok=1; break; fi
  sleep 1
done

echo "  namespace instance-1: ${n1} run(s) of ${JOB}"
echo "  namespace instance-2: ${n2} run(s) of ${JOB}"

if [ "$ok" = "1" ]; then
  echo "PASS: each instance exported its own runs under its own namespace"
  exit 0
fi
echo "FAIL: a namespace is missing runs. Check: docker logs dim-instance-1 | grep -i openlineage"
echo "      and that Marquez answers at ${MARQUEZ_URL}/api/v1/namespaces"
exit 1
