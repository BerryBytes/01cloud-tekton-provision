// Copyright BerryBytes.
// All Rights Reserved

// Package main provides the main starting function of project 01cloud tekton provision
package main

// Importing the Libraries
import (
	"net/http"
	_ "net/http/pprof"
	"os"

	connection_handler "github.com/berrybytes/01cloud-tekton-provision/src"
	"github.com/berrybytes/01cloud-tekton-provision/src/constants"
	"github.com/berrybytes/01cloud-tekton-provision/src/helper"
	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
)

// Main function for starting the 01cloud-tekton-provision server
func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error getting env, not comming through %v", err)
	}
	logLevel := log.InfoLevel
	if os.Getenv("DEBUG") == "true" {
		logLevel = log.DebugLevel
	}
	log.SetLevel(logLevel)
	ch := make(chan bool)
	log.Info("BuildWorkflow routine starting...")
	queue := helper.NewQueue().GetQueue()
	functionList := map[string]func(interface{}) error{
		constants.CREATE_CLUSTER: func(i interface{}) error {
			wfController, err := connection_handler.New(i)
			if err != nil {
				_ = wfController.SendErrorMessage(constants.ERROR_CREATE_CONFIG, err.Error())
				log.Error(err)
				return err
			}
			wfController.CreatePipeline()
			return nil
		},
		constants.VCLUSTER_PROVISION: func(i interface{}) error {
			plController, err := connection_handler.New(i)
			if err != nil {
				_ = plController.SendErrorMessage(constants.ERROR_CREATE_CONFIG, err.Error())
				log.Error(err)
				return err
			}
			plController.CreaeVCluster()
			return nil
		},
		constants.VALIDATE_CONFIG: func(i interface{}) error {
			connection_handler.ValidateConfig(i)
			return nil
		},
	}
	for name, function := range functionList {
		go queue.Subscribe(name, function)
	}
	go func() {
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()
	<-ch
}
