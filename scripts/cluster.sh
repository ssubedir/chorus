#!/usr/bin/env bash

set -e

echo "[0] Checking for existing processes..."
# Kill any existing chorus processes
pkill -f "chorus" || true
sleep 1

echo "[1] Checking for chorus server binary..."
if [ ! -f "bin/chorus" ]; then
    echo "Server binary not found, building..."
    go build -o bin/chorus ./cmd/chorus
else
    echo "Server binary found at bin/chorus"
fi

echo "[2] Starting 3-node cluster with log files..."

# Create logs directory if missing
mkdir -p logs

# Start nodes in background, redirecting logs
./bin/chorus -config configs/node1.json > logs/node1.log 2>&1 &
PID1=$!

./bin/chorus -config configs/node2.json > logs/node2.log 2>&1 &
PID2=$!

./bin/chorus -config configs/node3.json > logs/node3.log 2>&1 &
PID3=$!

echo "Cluster started:"
echo " - Node1 PID: $PID1 (logs/node1.log)"
echo " - Node2 PID: $PID2 (logs/node2.log)"
echo " - Node3 PID: $PID3 (logs/node3.log)"
echo ""
echo "Press CTRL+C to stop the cluster..."

# Trap Ctrl-C (SIGINT)
trap "echo ''; echo 'Stopping cluster...'; kill $PID1 $PID2 $PID3 2>/dev/null; wait; echo 'Cluster stopped.'; exit 0" INT

# Wait forever until Ctrl-C
while true; do
    sleep 1
done
