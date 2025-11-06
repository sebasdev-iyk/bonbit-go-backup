# Bomberman Game Project

This project contains a Bomberman game implementation with both standalone and multiplayer versions. The multiplayer version uses a Go WebSocket server to enable real-time gameplay for up to 4 players across different devices.

## Project Structure

- `index.html`: Standalone single-player Bomberman game
- `bomberman-server/`: Multiplayer version with Go WebSocket server
  - `main.go`: Go WebSocket server implementation
  - `index.html`: Multiplayer client interface using WebSocket
  - `go.mod` / `go.sum`: Go module dependencies
  - `run.sh`: Script to start the server and expose it via ngrok
  - `README.md`: Server-specific documentation

## Features

### Single Player Version (`/index.html`)
- Classic Bomberman gameplay with 2 players on one device
- Player 1: WASD keys to move, SPACEBAR to place bomb
- Player 2: Arrow keys to move, M key to place bomb
- Destructible and indestructible walls
- Lives system and game over detection

### Multiplayer Version (`/bomberman-server/`)
- Up to 4 players in one game (online multiplayer)
- Real-time synchronization via WebSockets
- Connection status indicators
- Automatic player assignment when players join
- Shared game state management
- Works across different devices/laptops
- Accessible via public URL using ngrok tunnel

## How to Run

### Standalone Version
Simply open `index.html` in a web browser.

### Multiplayer Version (Online with multiple devices)
1. Ensure you have Go and ngrok installed on your system
2. Navigate to the `bomberman-server` directory
3. Run the server using the provided script:
   ```bash
   cd bomberman-server
   ./run.sh
   ```
4. The script will:
   - Build and start the Go server
   - Expose it via ngrok for external access
   - Provide a public URL to share with other players
5. Share the public ngrok URL with up to 3 other players
6. Each player opens the URL in their browser and joins the same game
7. All players use the same controls: WASD to move, SPACEBAR to place bomb

## Game Mechanics

- Players can move through empty spaces
- Players can place bombs that explode after a timer
- Explosions destroy destructible walls and damage players
- Players have 3 lives and respawn at safe locations when hit
- Game ends when only one player remains alive

## Technical Details

- Frontend: HTML5, SVG rendering, JavaScript
- Backend: Go with Gorilla WebSocket library
- Communication: JSON over WebSockets
- Game State: Server-authoritative with client-side rendering
- Real-time multiplayer: Works across different devices via WebSocket connection

## Controls

### Multiplayer Version (All players use the same controls)
- `WASD` to move
- `SPACEBAR` to place bomb

### Single Player Version
- Player 1: `WASD` to move, `SPACEBAR` to place bomb
- Player 2: Arrow keys to move, `M` to place bomb

## Fixed Issues

- Fixed "Cannot read properties of null (reading 'forEach')" error that occurred when game arrays were null
- Added proper null checks for bombs and explosions arrays
- Ensured server properly initializes empty arrays to prevent null values

## Dependencies

- Go (for server)
- Gorilla WebSocket library (for Go server)
- ngrok (for external access in multiplayer mode)

## Architecture

The multiplayer version uses a client-server architecture:
- Server maintains authoritative game state
- Clients connect via WebSocket and receive game state updates
- Client input is sent to server for processing
- Game state is broadcast to all connected clients at regular intervals
- Supports up to 4 players connecting from different devices simultaneously

## Online Multiplayer Setup

To play with friends on different devices:
1. Host starts the server with `./run.sh`
2. Host shares the public ngrok URL with friends
3. Each player opens the URL in their browser
4. Up to 4 players can join and play together
5. Each player gets assigned a different player number and color
6. Game state is synchronized across all clients in real-time