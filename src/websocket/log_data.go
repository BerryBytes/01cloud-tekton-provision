package websocket

import (
	"sync"

	"github.com/gorilla/websocket"
)

// This is the struct to maintain the log steps type and step used while creating the steps
type LogSteps struct {
	Type string
	Step int
}

func GetSteps() []LogSteps {
	var data []LogSteps
	data = append(data, LogSteps{Type: "Cloning Repository", Step: 1})
	data = append(data, LogSteps{Type: "Building Image", Step: 2})
	data = append(data, LogSteps{Type: "Pushing Image", Step: 3})
	return data
}

type WsController struct {
	wsConn *websocket.Conn
	mutex  *sync.Mutex
}
