#!/usr/bin/env bash

# Build the project
echo "Building the project..."
(cd frontend/roommate-dashboard && npm install)
(cd frontend/roommate-dashboard && npm run build)
mkdir -p build/dist && cp -r frontend/roommate-dashboard/dist/* build/dist/

(cd backend && go build -o ../build/RoommateDashboard)

./build/RoommateDashboard