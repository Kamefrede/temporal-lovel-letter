#!/usr/bin/env bash

GREEN='\033[0;32m'
WHITE='\033[0m'

# Start Temporal server in the background
temporal server start-dev --ip 0.0.0.0 --namespace temporal-demo --db-filename /temporal-data/temporal.db &
TEMPORAL_PID=$!

# Function to check if Temporal server is healthy
echo -e "${GREEN}Checking namespace status:${WHITE}"
until temporal operator search-attribute list --namespace temporal-demo; do
  echo -e "${GREEN}Waiting for namespace cache to refresh...${WHITE}"
  sleep 3
done
echo -e "${GREEN}Namespace cache refreshed.${WHITE}"

# Create search attributes
echo -e "${GREEN}Creating demo search attributes:${WHITE}"
temporal operator search-attribute create --namespace "temporal-demo" \
  --name Progress --type Keyword \
  --name Priority --type Keyword \
  --name Region --type Keyword \
  --name Owner --type Keyword

# Wait for the Temporal server process to finish
wait $TEMPORAL_PID
