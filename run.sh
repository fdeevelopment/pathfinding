#!/usr/bin/env bash
set -e

# Add Go and Flutter SDK to PATH if not already present
export PATH="$HOME/development/flutter/bin:$HOME/development/go/bin:$PATH"

WORKSPACE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
echo "================================================================="
echo "🚀 Pathfinding Benchmark & Visualizer Suite"
echo "================================================================="

# 1. Start Go Backend
echo "[1/2] Starte Go Backend (Port 8088)..."
cd "$WORKSPACE_DIR/backend"
go build -o pathfinding-server main.go
./pathfinding-server &
BACKEND_PID=$!
echo "      Backend läuft (PID: $BACKEND_PID)"

cleanup() {
    echo ""
    echo "Stoppe Backend Server (PID: $BACKEND_PID)..."
    kill $BACKEND_PID 2>/dev/null || true
}
trap cleanup EXIT INT TERM

# Wait for backend to be online
echo "Warte auf Backend-Initialisierung..."
until curl -s http://localhost:8088/api/status > /dev/null; do
    sleep 0.5
done
echo "✓ Backend API ist online auf http://localhost:8088"

# 2. Start Flutter Web Frontend
echo "[2/2] Starte Flutter Frontend auf http://localhost:3000..."
cd "$WORKSPACE_DIR/frontend"
flutter run -d chrome --web-port 3000 --web-browser-flag "--disable-web-security"

wait $BACKEND_PID
