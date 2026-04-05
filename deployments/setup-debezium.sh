#!/usr/bin/env bash
set -euo pipefail

CONNECT_URL="${KAFKA_CONNECT_URL:-http://localhost:8083}"
CONNECTOR_FILE="$(dirname "$0")/debezium-connector.json"

echo "Waiting for Kafka Connect to be healthy..."
for i in $(seq 1 30); do
  if curl -s "$CONNECT_URL/" | grep -q "version"; then
    echo "Kafka Connect is ready."
    break
  fi
  echo "Attempt $i/30 — waiting 5s..."
  sleep 5
done

echo "Registering Debezium connector..."
curl -s -X POST \
  -H "Content-Type: application/json" \
  --data "@$CONNECTOR_FILE" \
  "$CONNECT_URL/connectors"

echo ""
echo "Verifying connector status..."
sleep 3
curl -s "$CONNECT_URL/connectors/gist-postgres-connector/status" | python3 -m json.tool

echo ""
echo "Listing Kafka topics..."
docker compose -f "$(dirname "$0")/docker-compose.dev.yml" exec kafka \
  kafka-topics --bootstrap-server localhost:9092 --list | grep dbserver || echo "Topics not yet created"

echo "Debezium setup complete."
