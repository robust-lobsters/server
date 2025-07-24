package network

import "github.com/gorilla/websocket"

type Client struct {
	Conn *websocket.Conn
	Id   string
}

func NewClient(conn *websocket.Conn, id string) *Client {
	return &Client{
		Conn: conn,
		Id:   id,
	}
}
