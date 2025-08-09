package game

import "encoding/json"

type GameEngine interface {
	HandleEvent(event EventMessage) EventMessage
}

// 이벤트 처리에 필요한 데이터
type EventMessage struct {
	Type      string          // eventType
	Content   json.RawMessage // data
	Publisher string          // 디버깅 용도
}
