package connection_handler

import (
	"time"

	"github.com/berrybytes/01cloud-tekton-provision/model"
)

func (plController *PipelineController) SendErrorMessage(code int, message string) error {
	errorMessage := model.ErrorMessage{
		ClusterId: int(plController.Input.ID),
		Code:      code,
		Message:   message,
		Source:    "tekton-provision",
		Time:      time.Now(),
	}
	err := plController.MessageBroker.GetQueue().Publish("error-queue", errorMessage)
	if err != nil {
		return err
	}
	return nil
}
