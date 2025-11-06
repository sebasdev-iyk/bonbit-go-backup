# Bomberman Multiplayer Game

A 4-player online Bomberman game built with Go backend and HTML/JavaScript frontend.

## How to Play

1. Player 1 (Red): WASD to move, SPACEBAR to place bomb
2. Player 2 (Blue): Arrow keys to move, M to place bomb
3. Player 3 (Green): IJKL to move, , to place bomb
4. Player 4 (Purple): TFHG to move, R to place bomb

## Setup Instructions

1. Install Go if not already installed
2. Install ngrok if not already installed
3. Run the server using the provided script:
   ```bash
   cd bomberman-server
   ./run.sh
   ```
4. The script will start the game server and expose it via ngrok
5. Share the ngrok URL with other players to join the game

## Architecture

- Go backend server using WebSockets for real-time communication
- JavaScript frontend with HTML5 SVG for rendering
- 4-player support with unique controls for each player
- Game state synchronization across all clients
- Collision detection and bomb/explosion mechanics

## Testing with curl

You can test the WebSocket connection using a tool that supports WebSocket testing, or by opening the URL in a browser where the game interface will load.