// Package websocket provides the methods to emit the logs and status in the websocket
package websocket

import (
	"encoding/json"
	"errors"
	"sync"

	"github.com/berrybytes/01cloud-tekton-provision/connection"
	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"
	apiv1 "k8s.io/api/core/v1"
)

type Interface interface {
	EmitLogs(id int64, resp, typ, name, taskName, stepName string)
	EmitWatcher(id int64, resp map[string]interface{}, name string)
	EmitEvents(id int64, event *apiv1.Event)
	WriteMessage(id int64, data []byte)
	Destroy()
}

func New(id int64) *WsController {
	return &WsController{
		wsConn: connection.WebsocketConn(id),
		mutex:  &sync.Mutex{},
	}

}

func (controller *WsController) Destroy() {
	connection.CloseWebsocketConn(controller.wsConn)
}

// Emit Logs publishes the logs of realtime to websocket
func (controller *WsController) EmitLogs(id int64, resp, typ, name, taskName, stepName string) {
	mp := &map[string]interface{}{
		"type":          typ,
		"task_name":     taskName,
		"step_name":     stepName,
		"data":          resp,
		"workflow_name": name,
	}
	data, err := json.Marshal(mp)
	if err != nil {
		log.Error(err)
		return
	}
	controller.WriteMessage(id, data)
}

func (controller *WsController) EmitWatcher(id int64, resp map[string]interface{}, name string) {
	mp := &map[string]interface{}{
		"type": "create-cluster-watcher",
		"data": resp,
		"name": name,
	}
	data, err := json.Marshal(mp)
	if err != nil {
		log.Error(err)
		return
	}
	controller.WriteMessage(id, data)
	log.Debug("status-sent")
}

func (controller *WsController) EmitEvents(id int64, event *apiv1.Event) {
	convertedData, err := ConvertDataToMap(event)
	if err != nil {
		log.Error("error converting interface to map ", err)
		return
	}

	mp := &map[string]interface{}{
		"type":      "activity-logs",
		"data":      convertedData,
		"namespace": event.Namespace,
	}
	data, err := json.Marshal(mp)
	if err != nil {
		log.Error(err)
		return
	}
	controller.WriteMessage(id, data)
	log.Debug("status-sent")
}

func (controller *WsController) WriteMessage(id int64, data []byte) {
	if controller.mutex != nil {
		controller.mutex.Lock()
		defer controller.mutex.Unlock()
	}

	err := controller.wsConn.WriteMessage(websocket.BinaryMessage, data)
	if err != nil {
		controller.reEstablishConnection(id, data)
		return
	}
}

func (controller *WsController) reEstablishConnection(id int64, data []byte) {
	controller.wsConn = connection.WebsocketConn(id)
	err := controller.wsConn.WriteMessage(websocket.BinaryMessage, data)
	if err != nil {
		log.Error(err)
	}
}

func ConvertDataToMap(data interface{}) (map[string]interface{}, error) {
	var res map[string]interface{}
	dataByte, _ := json.Marshal(data)
	if err := json.Unmarshal(dataByte, &res); err != nil {
		return nil, errors.New("can't convert interface{} to map")
	}
	return res, nil
}
