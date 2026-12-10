package tekton

import (
	"context"

	"github.com/berrybytes/01cloud-tekton-provision/model"
	"github.com/sirupsen/logrus"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func ApplyTask(task *v1.Task, plController *model.Pipeline) (*v1.Task, error) {
	_, err := plController.TektonClient.Tasks(plController.Input.Namespace).Get(context.Background(), task.Name, metav1.GetOptions{})
	if err == nil {
		err = plController.TektonClient.Tasks(plController.Input.Namespace).Delete(context.Background(), task.Name, metav1.DeleteOptions{})
		if err != nil {
			logrus.Infof("error occur on update %s task. ", err)
			return nil, err
		}
	}
	task, err = plController.TektonClient.Tasks(plController.Input.Namespace).Create(context.Background(), task, metav1.CreateOptions{})
	if err != nil {
		logrus.Infof("error occur on create %s task. ", err)
		return nil, err
	}
	logrus.Infof("successfully created %s task. ", task.Name)
	return task, nil
}

func ApplyPipeline(pipeline *v1.Pipeline, plController *model.Pipeline) (*v1.Pipeline, error) {
	_, err := plController.TektonClient.Pipelines(plController.Input.Namespace).Get(context.Background(), pipeline.Name, metav1.GetOptions{})
	if err == nil {
		err = plController.TektonClient.Pipelines(plController.Input.Namespace).Delete(context.Background(), pipeline.Name, metav1.DeleteOptions{})
		if err != nil {
			logrus.Infof("error occur on update %s pipeline. ", err)
			return nil, err
		}
	}
	pipeline, err = plController.TektonClient.Pipelines(plController.Input.Namespace).Create(context.Background(), pipeline, metav1.CreateOptions{})
	if err != nil {
		logrus.Infof("error occur on create %s pipeline. ", err)
		return nil, err
	}
	logrus.Infof("successfully created %s pipeline. ", pipeline.Name)
	return pipeline, nil
}

func CreatePipelineRun(pl *v1.PipelineRun, plController *model.Pipeline) (*v1.PipelineRun, error) {
	_, err := plController.TektonClient.PipelineRuns(plController.Input.Namespace).Get(context.Background(), pl.Name, metav1.GetOptions{})
	if err == nil {
		err = plController.TektonClient.PipelineRuns(plController.Input.Namespace).Delete(context.Background(), pl.Name, metav1.DeleteOptions{})
		if err != nil {
			logrus.Infof("error occur on update %s pipeline. ", err)
			return nil, err
		}
	}
	pl.GenerateName = plController.Input.Namespace
	pr, err := plController.TektonClient.PipelineRuns(plController.Input.Namespace).Create(context.Background(), pl, metav1.CreateOptions{})
	if err != nil {
		logrus.Infof("error occur on create %s pipeline run.", err)
		return nil, err
	}
	logrus.Infof("successfully created %s pipelinerun.", pr.Name)
	return pr, nil
}

func DeletePipelineRun(plController *model.Pipeline, name string) error {
	_, err := plController.TektonClient.PipelineRuns(plController.Input.Namespace).Get(context.Background(), name, metav1.GetOptions{})
	if err == nil {
		err := plController.TektonClient.PipelineRuns(plController.Input.Namespace).Delete(context.Background(), name, metav1.DeleteOptions{})
		if err != nil {
			logrus.Infof("error occur on delete %v pipeline run.", err)
			return err
		}
	}
	return err
}
