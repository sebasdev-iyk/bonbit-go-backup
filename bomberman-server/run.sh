#!/bin/bash

# Run the bomberman server and expose it using ngrok
echo "Starting Bomberman server..."

# Get the directory of this script
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Build the server
cd "$SCRIPT_DIR"
go build -o server .

# Run the server in background
./server &
SERVER_PID=$!

# Wait a moment for the server to start
sleep 2

echo "Server started with PID: $SERVER_PID"

# Get the ngrok token from the file
NGROK_TOKEN=$(cat /home/sebastian/sebastian/bonbit/ngrok)

# Configure ngrok
if [ ! -f ./ngrok ]; then
    echo "Error: ngrok binary not found in current directory"
    exit 1
fi

echo "$NGROK_TOKEN" | ./ngrok config add-authtoken

if [ $? -ne 0 ]; then
    echo "Error: Failed to configure ngrok with token"
    exit 1
fi

# Start ngrok to expose the server
./ngrok http 8080 &
NGROK_PID=$!

# Wait a moment for ngrok to start
sleep 5

echo "Ngrok tunnel established. Server is accessible at:"
if curl -s http://localhost:4040/api/tunnels | grep -q "https://"; then
    TUNNEL_URL=$(curl -s http://localhost:4040/api/tunnels | grep -o 'https://[^"]*.ngrok.io' | head -n 1)
    echo "Public URL: $TUNNEL_URL"
    echo "Share this URL with other players to join the game"
else
    echo "Could not retrieve the public URL. Check ngrok dashboard at http://localhost:4040"
fi

# Keep the script running
wait $SERVER_PID $NGROK_PID

# Clean up when script exits
trap "kill $SERVER_PID $NGROK_PID" EXIT