package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	BOARD_SIZE = 15
	EMPTY      = 0
	WALL_INDESTUCTIBLE = 1
	WALL_DESTRUCTIBLE  = 2
	BOMB       = 3
	EXPLOSION  = 4
)

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Player struct {
	ID    int      `json:"id"`
	X     int      `json:"x"`
	Y     int      `json:"y"`
	Lives int      `json:"lives"`
	Color string   `json:"color"`
	Active bool    `json:"active"`
}

type Bomb struct {
	X             int `json:"x"`
	Y             int `json:"y"`
	Timer         int `json:"timer"`
	PlayerIndex   int `json:"playerIndex"`
	ExplosionRadius int `json:"explosionRadius"`
}

type Explosion struct {
	X int `json:"x"`
	Y int `json:"y"`
	Timer int `json:"timer"`
	PlayerIndex int `json:"playerIndex"`
}

type GameState struct {
	Board     [BOARD_SIZE][BOARD_SIZE]int `json:"board"`
	Players   []Player                    `json:"players"`
	Bombs     []Bomb                      `json:"bombs"`
	Explosions []Explosion                `json:"explosions"`
	GameOver  bool                        `json:"gameOver"`
	Winner    *int                        `json:"winner"`
}

type Client struct {
	ID     int
	Conn   *websocket.Conn
	Game   *Game
	Send   chan []byte
	Player *Player
}

type Game struct {
	ID          string
	Clients     map[*Client]bool
	ClientMutex sync.RWMutex
	Broadcast   chan []byte
	Register    chan *Client
	Unregister  chan *Client
	GameState   GameState
	GameMutex   sync.RWMutex
	NextPlayerID int
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

func NewGame() *Game {
	game := &Game{
		ID:          "default",
		Clients:     make(map[*Client]bool),
		Broadcast:   make(chan []byte),
		Register:    make(chan *Client),
		Unregister:  make(chan *Client),
		NextPlayerID: 0,
	}
	
	// Initialize the board
	game.GameState.Board = [BOARD_SIZE][BOARD_SIZE]int{}
	game.initializeBoard()
	
	// Initialize players
	game.GameState.Players = []Player{
		{ID: 0, X: -1, Y: -1, Lives: 3, Color: "#ff4444", Active: false}, // Initially inactive
		{ID: 1, X: -1, Y: -1, Lives: 3, Color: "#4488ff", Active: false}, // Initially inactive
		{ID: 2, X: -1, Y: -1, Lives: 3, Color: "#44ff88", Active: false}, // Initially inactive
		{ID: 3, X: -1, Y: -1, Lives: 3, Color: "#ff44ff", Active: false}, // Initially inactive
	}
	
	// Initialize bombs and explosions as empty slices to ensure they're not nil
	game.GameState.Bombs = []Bomb{}
	game.GameState.Explosions = []Explosion{}
	
	return game
}

func (g *Game) initializeBoard() {
	// Paredes indestructibles en el perímetro
	for i := 0; i < BOARD_SIZE; i++ {
		g.GameState.Board[0][i] = WALL_INDESTUCTIBLE
		g.GameState.Board[BOARD_SIZE-1][i] = WALL_INDESTUCTIBLE
		g.GameState.Board[i][0] = WALL_INDESTUCTIBLE
		g.GameState.Board[i][BOARD_SIZE-1] = WALL_INDESTUCTIBLE
	}
	
	// Paredes indestructibles internas (patrón de tablero)
	for i := 0; i < BOARD_SIZE; i += 2 {
		for j := 0; j < BOARD_SIZE; j += 2 {
			if i == 0 || i == BOARD_SIZE-1 || j == 0 || j == BOARD_SIZE-1 {
				continue
			}
			g.GameState.Board[i][j] = WALL_INDESTUCTIBLE
		}
	}
	
	// Bloques destructibles (distribuidos aleatoriamente)
	for i := 1; i < BOARD_SIZE-1; i++ {
		for j := 1; j < BOARD_SIZE-1; j++ {
			if g.GameState.Board[i][j] == EMPTY && (i+j)%3 == 0 {
				// No poner bloques cerca de los jugadores iniciales
				if (i < 3 && j < 3) || (i > BOARD_SIZE-4 && j > BOARD_SIZE-4) || 
				   (i < 3 && j > BOARD_SIZE-4) || (i > BOARD_SIZE-4 && j < 3) {
					continue
				}
				g.GameState.Board[i][j] = WALL_DESTRUCTIBLE
			}
		}
	}
}

func (g *Game) Run() {
	ticker := time.NewTicker(100 * time.Millisecond) // ~10 FPS
	defer ticker.Stop()
	
	for {
		select {
		case client := <-g.Register:
			g.ClientMutex.Lock()
			g.Clients[client] = true
			// Assign a player if available
			assignedPlayer := false
			for i := range g.GameState.Players {
				if !g.GameState.Players[i].Active { // Not active yet
					g.GameState.Players[i].X = getSpawnX(i)
					g.GameState.Players[i].Y = getSpawnY(i)
					g.GameState.Players[i].Lives = 3  // Reset lives to 3 when player joins
					g.GameState.Players[i].Active = true
					client.Player = &g.GameState.Players[i]
					client.ID = i
					assignedPlayer = true
					if i >= g.NextPlayerID {
						g.NextPlayerID = i + 1
					}
					break
				}
			}
			g.ClientMutex.Unlock()
			
			if assignedPlayer {
				// Send updated game state to all clients to reflect the new player
				g.GameMutex.RLock()
				updatedState, _ := json.Marshal(g.GameState)
				g.ClientMutex.RLock()
				for c := range g.Clients {
					select {
					case c.Send <- updatedState:
					default:
						close(c.Send)
						delete(g.Clients, c)
					}
				}
				g.ClientMutex.RUnlock()
				g.GameMutex.RUnlock()
				
				// Also send a personalized message to the new client confirming their assignment
				confirmationMsg := fmt.Sprintf(`{"type":"playerAssigned","playerId":%d}`, client.ID)
				select {
				case client.Send <- []byte(confirmationMsg):
				default:
					// Client might be disconnected, ignore
				}
			} else {
				// No more players available, send current state anyway
				g.GameMutex.RLock()
				currentState, _ := json.Marshal(g.GameState)
				client.Send <- currentState
				g.GameMutex.RUnlock()
			}
			
		case client := <-g.Unregister:
			g.ClientMutex.Lock()
			if _, ok := g.Clients[client]; ok {
				delete(g.Clients, client)
				close(client.Send)
				
				// Mark player as inactive if they disconnect
				if client.Player != nil {
					client.Player.X = -1
					client.Player.Y = -1
					client.Player.Active = false
					client.Player.Lives = 0  // Set lives to 0 to ensure proper removal from display
				}
			}
			g.ClientMutex.Unlock()
			
			// Broadcast updated game state to all remaining clients
			g.GameMutex.RLock()
			updatedState, _ := json.Marshal(g.GameState)
			g.ClientMutex.RLock()
			for remainingClient := range g.Clients {
				select {
				case remainingClient.Send <- updatedState:
				default:
					close(remainingClient.Send)
					delete(g.Clients, remainingClient)
				}
			}
			g.ClientMutex.RUnlock()
			g.GameMutex.RUnlock()
			
		case message := <-g.Broadcast:
			g.ClientMutex.RLock()
			for client := range g.Clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(g.Clients, client)
				}
			}
			g.ClientMutex.RUnlock()
			
		case <-ticker.C:
			g.updateGame()
			g.GameMutex.RLock()
			gameState, _ := json.Marshal(g.GameState)
			g.ClientMutex.RLock()
			for client := range g.Clients {
				select {
				case client.Send <- gameState:
				default:
					close(client.Send)
					delete(g.Clients, client)
				}
			}
			g.ClientMutex.RUnlock()
			g.GameMutex.RUnlock()
		}
	}
}

func getSpawnX(playerID int) int {
	switch playerID {
	case 0: return 1
	case 1: return 13
	case 2: return 1
	case 3: return 13
	default: return 1
	}
}

func getSpawnY(playerID int) int {
	switch playerID {
	case 0: return 1
	case 1: return 13
	case 2: return 13
	case 3: return 1
	default: return 1
	}
}

func (g *Game) updateGame() {
	g.GameMutex.Lock()
	defer g.GameMutex.Unlock()
	
	// Update bombs
	for i := len(g.GameState.Bombs) - 1; i >= 0; i-- {
		g.GameState.Bombs[i].Timer--
		
		if g.GameState.Bombs[i].Timer <= 0 {
			// Bomb explodes
			bomb := g.GameState.Bombs[i]
			g.createExplosion(bomb.X, bomb.Y, bomb.ExplosionRadius, bomb.PlayerIndex)
			g.GameState.Bombs = append(g.GameState.Bombs[:i], g.GameState.Bombs[i+1:]...)
		}
	}
	
	// Update explosions
	for i := len(g.GameState.Explosions) - 1; i >= 0; i-- {
		g.GameState.Explosions[i].Timer--
		
		if g.GameState.Explosions[i].Timer <= 0 {
			g.GameState.Explosions = append(g.GameState.Explosions[:i], g.GameState.Explosions[i+1:]...)
		}
	}
}

func (g *Game) createExplosion(x, y, radius, playerIndex int) {
	// Center of the explosion
	g.GameState.Explosions = append(g.GameState.Explosions, Explosion{
		X: x, Y: y, Timer: 30, PlayerIndex: playerIndex,
	})
	
	// Directions: up, down, left, right
	directions := []Position{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	
	for _, dir := range directions {
		for r := 1; r <= radius; r++ {
			newX := x + dir.X * r
			newY := y + dir.Y * r
			
			// Check board limits
			if newX < 0 || newX >= BOARD_SIZE || newY < 0 || newY >= BOARD_SIZE {
				break
			}
			
			// Check if there's an indestructible wall
			if g.GameState.Board[newY][newX] == WALL_INDESTUCTIBLE {
				break
			}
			
			// Add explosion
			g.GameState.Explosions = append(g.GameState.Explosions, Explosion{
				X: newX, Y: newY, Timer: 30, PlayerIndex: playerIndex,
			})
			
			// If there's a destructible wall, destroy it
			if g.GameState.Board[newY][newX] == WALL_DESTRUCTIBLE {
				g.GameState.Board[newY][newX] = EMPTY
				break
			}
		}
	}
}

func (g *Game) playerHit(playerIndex int) {
	if playerIndex < 0 || playerIndex >= 4 {
		return
	}
	
	player := &g.GameState.Players[playerIndex]
	player.Lives--
	
	// Check if player died
	if player.Lives <= 0 {
		player.X = -1 // Mark as inactive
		player.Y = -1
		player.Active = false // Ensure player is marked as inactive
		
		// Check game over
		activePlayers := 0
		lastPlayer := -1
		for i := 0; i < 4; i++ {
			if g.GameState.Players[i].X != -1 && g.GameState.Players[i].Lives > 0 {
				activePlayers++
				lastPlayer = i
			}
		}
		
		if activePlayers <= 1 {
			g.GameState.GameOver = true
			if activePlayers == 1 {
				g.GameState.Winner = &lastPlayer
			}
		}
	} else {
		// Respawn at safe position
		player.X = getSpawnX(playerIndex)
		player.Y = getSpawnY(playerIndex)
	}
}

// Reset the entire game state to initial values
func (g *Game) resetGameState() {
	// Reset the board
	g.initializeBoard()
	
	// Reset players (only active players get reset to active state, inactive ones remain inactive)
	for i := 0; i < 4; i++ {
		if g.GameState.Players[i].Active {
			g.GameState.Players[i].X = getSpawnX(i)
			g.GameState.Players[i].Y = getSpawnY(i)
			g.GameState.Players[i].Lives = 3
		} else {
			// Inactive players remain inactive
			g.GameState.Players[i].X = -1
			g.GameState.Players[i].Y = -1
			g.GameState.Players[i].Lives = 3 // But reset lives to 3 in case they join later
		}
	}
	
	// Clear bombs and explosions
	g.GameState.Bombs = []Bomb{}
	g.GameState.Explosions = []Explosion{}
	
	// Reset game over state
	g.GameState.GameOver = false
	g.GameState.Winner = nil
	
	// Broadcast the reset state to all clients
	g.ClientMutex.RLock()
	if len(g.Clients) > 0 {
		// Create a new game state for reset
		resetState, _ := json.Marshal(g.GameState)
		for c := range g.Clients {
			select {
			case c.Send <- resetState:
			default:
				close(c.Send)
				delete(g.Clients, c)
			}
		}
	}
	g.ClientMutex.RUnlock()
}

func (g *Game) HandleInput(client *Client, input InputMessage) {
	g.GameMutex.Lock()
	defer g.GameMutex.Unlock()
	
	if client.Player == nil || client.Player.Lives <= 0 {
		return
	}
	
	playerID := client.ID
	player := &g.GameState.Players[playerID]
	
	switch input.Action {
	case "move":
		newX, newY := player.X, player.Y
		
		switch input.Direction {
		case "up":    newY--
		case "down":  newY++
		case "left":  newX--
		case "right": newX++
		}
		
		// Check if movement is valid
		if newX < 0 || newX >= BOARD_SIZE || newY < 0 || newY >= BOARD_SIZE {
			return
		}
		if g.GameState.Board[newY][newX] == WALL_INDESTUCTIBLE || 
		   g.GameState.Board[newY][newX] == WALL_DESTRUCTIBLE {
			return
		}
		
		// Check if there's another bomb in the position
		for _, bomb := range g.GameState.Bombs {
			if bomb.X == newX && bomb.Y == newY {
				return
			}
		}
		
		// Check if there's another player in the position
		for i, p := range g.GameState.Players {
			if i != playerID && p.X == newX && p.Y == newY && p.Lives > 0 {
				return
			}
		}
		
		// Check if there's an explosion in the position
		for _, exp := range g.GameState.Explosions {
			if exp.X == newX && exp.Y == newY {
				g.playerHit(playerID)
				return
			}
		}
		
		player.X = newX
		player.Y = newY
		
	case "placeBomb":
		// Check if there's already a bomb in this position
		hasBomb := false
		for _, bomb := range g.GameState.Bombs {
			if bomb.X == player.X && bomb.Y == player.Y {
				hasBomb = true
				break
			}
		}
		
		if !hasBomb {
			g.GameState.Bombs = append(g.GameState.Bombs, Bomb{
				X: player.X,
				Y: player.Y,
				Timer: 100,
				PlayerIndex: playerID,
				ExplosionRadius: 2,
			})
		}
	}
	
	// Handle game reset request
	if input.Action == "resetGame" {
		// Only allow reset if the game is over
		if g.GameState.GameOver {
			// Reset the game state
			g.resetGameState()
		}
	}
}

type InputMessage struct {
	Action    string `json:"action"`
	Direction string `json:"direction"`
}

func handleWebSocket(game *Game, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	
	client := &Client{
		Conn: conn,
		Game: game,
		Send: make(chan []byte, 256),
	}
	
	game.Register <- client
	
	go client.writePump()
	go client.readPump()
}

func (c *Client) writePump() {
	defer func() {
		c.Conn.Close()
	}()
	
	for {
		select {
		case message, ok := <-c.Send:
			if !ok {
				// Channel closed
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			
			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			
			w.Write(message)
			
			if err := w.Close(); err != nil {
				return
			}
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		c.Game.Unregister <- c
		c.Conn.Close()
	}()
	
	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
		
		var input InputMessage
		if err := json.Unmarshal(message, &input); err != nil {
			log.Printf("Error parsing input: %v", err)
			continue
		}
		
		c.Game.HandleInput(c, input)
	}
}

func handleHome(game *Game) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	}
}

func main() {
	game := NewGame()
	go game.Run()
	
	http.HandleFunc("/", handleHome(game))
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleWebSocket(game, w, r)
	})
	
	fmt.Println("Bomberman server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}