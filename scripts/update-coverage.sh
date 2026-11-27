#!/bin/sh
set -e

# If run from frontend directory, go up
[ -d "frontend" ] || cd ..

# Generate coverage inside docker container to avoid permission issues
# and ensure a consistent environment
cd frontend
docker compose -f ../docker-compose.dev.yaml exec frontend npm run coverage

# Read the percentage of covered lines
COVERAGE_JSON="coverage/coverage-summary.json"
if [ ! -f "$COVERAGE_JSON" ]; then
  echo "Error: $COVERAGE_JSON not found!"
  exit 1
fi

PCT=$(python3 -c "import json; print(int(json.load(open('$COVERAGE_JSON'))['total']['lines']['pct']))")

# Update README.md
cd ..
sed -i -E "s|!\[Coverage\]\(https://img\.shields\.io/badge/Coverage-[0-9]*%25-yellow\.svg\)|![Coverage](https://img.shields.io/badge/Coverage-${PCT}%25-yellow.svg)|g" README.md

echo "✅ Coverage badge updated to ${PCT}%"
