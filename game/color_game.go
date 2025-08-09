package game

import "encoding/json"

const TILE_SIZE = 5

type ColorGame struct {
	tile   [][]int
	scores []int
}

func NewColorGame() *ColorGame {
	game := &ColorGame{
		tile: make([][]int, TILE_SIZE),
	}

	for i := range game.tile {
		game.tile[i] = make([]int, TILE_SIZE)
	}

	return game
}

func (game *ColorGame) HandleEvent(message EventMessage) EventMessage {
	switch message.Type {
	case "flip":
		return game.handleFlipEvent(message)
	default:
		return EventMessage{}
	}
}

/*
1. 게임 진행 클릭 이벤트 (type: flip)
소켓 (클라이언트 -> 서버)
트리거 - 클라이언트
요청: 클릭 이벤트 : {tile:{row, col}, player}
publisher: client

응답: 클릭 후 타일 상태, 플레이어 타일 개수 (type: status / broadcast)
게임 판 전체 타일 상태 : tile[][]
플레이어별 타일 개수 : player[]
*/
func (game *ColorGame) handleFlipEvent(message EventMessage) EventMessage {
	var flipData FlipData
	json.Unmarshal(message.Content, &flipData)

	// TODO: validation 추가

	// tile을 조작 후 상태 업데이트
	selectedTile := flipData.Tile
	player := flipData.Player

	game.tile[selectedTile.Row][selectedTile.Column] = player
	game.scores[player]++

	// flip 이후 state 공유
	return EventMessage{}
}

type FlipData struct {
	Tile   Tile
	Player int
}

type Tile struct {
	Row    int
	Column int
}
