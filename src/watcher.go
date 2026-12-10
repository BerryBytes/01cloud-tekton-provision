package connection_handler

import (
	"context"
	"fmt"
	"time"

	smodel "github.com/berrybytes/01cloud-store/model"
	"github.com/berrybytes/01cloud-tekton-provision/model"
	"github.com/sirupsen/logrus"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
)

// WatchWorkflow watches the workflow live status
//
// It has 3 outcome phases
// 1. Running ( whenever the build job is running )
// 2. Completed ( If Job completes successfully
// 3. Error ( If any failure occurred while building the job)

type cPipelineChannel chan *model.ClusterPipeline

var mpContainer = map[string]bool{}

func (plController *PipelineController) WatchWorkflow(ctx context.Context) error {
	logrus.Info("started pipeline run watcher...")
	namespace := plController.Input.Namespace
	watcher, err := plController.TektonClient.PipelineRuns(namespace).Watch(ctx, metav1.ListOptions{})
	if err != nil {
		logrus.Error("Error occur on pipeline watcher :: ", err)
		return err
	}
	plog := model.PieplineLogs{}
	plog.Type = plController.Input.Type
	var pr *v1.PipelineRun
	var startAt, completedAt metav1.Time
	var ok bool
	var msg string
	cPipelineCh := make(cPipelineChannel)
	for {
		select {
		case ch := <-watcher.ResultChan():
			if ch.Object == nil {
				logrus.Info("channel object become nil")
				return fmt.Errorf("channel object is nil")
			}
			pr, ok = ch.Object.(*v1.PipelineRun)
			if !ok {
				logrus.Warn("pipeline run conversion is not compatible.")
				continue
			}
			switch ch.Type {
			case watch.Deleted:
				logrus.Infof("PipelineRun %s deleted.", pr.Name)
				return nil
			case watch.Added, watch.Modified:
				clusterPipeline := plController.GetClusterPipeline(ctx, pr)
				startedAt := pr.CreationTimestamp.Time
				plog.CreatedAt = startedAt.String()
				plog.Name = pr.Name
				if pr.Status.StartTime != nil {
					startAt = *pr.Status.StartTime
				}
				if pr.Status.CompletionTime != nil {
					completedAt = *pr.Status.CompletionTime
				}
				if len(pr.Status.Status.Conditions) > 0 {
					msg = pr.Status.Status.Conditions[0].Message
					plog.Status = pr.Status.Status.Conditions[0].Reason
				}
				if pr.Status.PipelineSpec != nil {
					_ = plController.MessageBroker.GetQueue().Publish("create-cluster-status", model.PublishMessage{
						Name:           pr.Name,
						Namespace:      plController.Input.Namespace,
						Type:           plController.Input.Type,
						Status:         string(pr.Status.Status.Conditions[0].Reason),
						HelmFileString: plController.Input.HelmFileString,
					})
					for _, child := range pr.Status.ChildReferences {
						cPipelineCh, err = plController.TaskRunWatcher(ctx, clusterPipeline, child.PipelineTaskName)
						if err != nil {
							logrus.Error(err)
						}
					}
					if cPipelineCh == nil {
						break
					}
					for chPipeline := range cPipelineCh {
						data := smodel.PublishData{
							Workflow: smodel.Workflow{
								TypeMeta:   pr.TypeMeta,
								ObjectMeta: pr.ObjectMeta,
								Status: smodel.WorkflowStatus{
									Phase:      smodel.NodePhase(plog.Status),
									StartedAt:  startAt,
									FinishedAt: completedAt,
									Message:    msg,
								},
							},
							Pipeline:  chPipeline.GetClusterPipeline(),
							CIRequest: plController.Input,
							Name:      pr.Name,
							Type:      plController.Input.Type,
							Namespace: plController.Input.Namespace,
						}
						logrus.Infof("pipeline step :: %v", data.Pipeline.Tasks)
						plController.StoreClient.ClusterWOrkflow().UpdateWorkflow(data)
						go plController.WsConn.EmitWatcher(plController.Input.ID, map[string]interface{}{
							"pipeline": chPipeline.GetClusterPipeline(),
							"workflow": map[string]interface{}{
								"phase":       plog.Status,
								"finished_at": completedAt,
								"started_at":  startedAt,
								"message":     msg,
							}}, pr.Name)
					}
				}
			}
		case <-ctx.Done():
			watcher.Stop()
			return nil
		}
		if !pr.Status.CompletionTime.IsZero() {
			switch pr.Status.Status.Conditions[0].Reason {
			case "Succeeded":
				logrus.Info("successful run pipeline")
				_ = plController.MessageBroker.GetQueue().Publish("create-cluster-status", model.PublishMessage{
					Name:      pr.Name,
					Namespace: plController.Input.Namespace,
					Type:      plController.Input.Type,
					Status:    string(pr.Status.Status.Conditions[0].Reason),
				})
				return nil
			case "Failed":
				msg := "Pipeline Failed."
				plController.sendFailedStatus(ctx, pr, msg)
				return fmt.Errorf("pipeline failed")
			}
		}
	}
}

func (p *PipelineController) TaskRunWatcher(ctx context.Context, cPipeline *model.ClusterPipeline, name string) (cPipelineChannel, error) {
	current := model.CurrentStatus{}
	currentTask := &model.Task{}
	cPipelineCh := make(cPipelineChannel)
	plog := model.PieplineLogs{
		Name:   cPipeline.Runner,
		Status: cPipeline.Status,
	}
	currentStep := &model.Step{}
	tr, err := p.TektonClient.TaskRuns(p.Input.Namespace).Watch(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("tekton.dev/pipelineTask=%s", name),
	})
	if err != nil {
		return cPipelineCh, err
	}
	go func() {
		for event := range tr.ResultChan() {
			taskRun, ok := event.Object.(*v1.TaskRun)
			if !ok {
				logrus.Warn("Unexpected object type received in watch event")
				continue
			}
			switch event.Type {
			case watch.Added, watch.Modified:
				currentTask.GetCurrentTaskState(taskRun.Status, taskRun.Spec.TaskRef.Name)
				current.Task = currentTask
				plog.PodName = taskRun.Status.PodName
				plog.TaskName = current.Task.Name
				for _, step := range taskRun.Status.Steps {
					currentStep.GetCurrentStepState(step)
					current.Step = currentStep
					model.UpdatePipelineStatus(cPipeline, &current)
					plog.ContainerName = step.Name
					if _, ok := mpContainer[plog.PodName+plog.ContainerName]; !ok {
						mpContainer[plog.PodName+plog.ContainerName] = true
						logrus.Infof("pod %s with container %s added", plog.PodName, plog.ContainerName)
						messageLog := fmt.Sprintf("%s pipeline progressing...", p.Input.Type)
						go p.WsConn.EmitLogs(p.Input.ID, messageLog, p.Input.Type, plog.Name, plog.TaskName, plog.ContainerName)
						time.Sleep(1 * time.Second)
						go p.WatchPodLog(ctx, plog)
					}
				}
				cPipelineCh <- cPipeline
			case watch.Deleted:
				logrus.Debugf("Task %s deleted.", taskRun.Name)
			}
			if !taskRun.Status.CompletionTime.IsZero() {
				currentTask.GetCurrentTaskState(taskRun.Status, taskRun.Spec.TaskRef.Name)
				current.Task = currentTask
				for _, step := range taskRun.Status.Steps {
					currentStep.GetCurrentStepState(step)
					current.Step = currentStep
					model.UpdatePipelineStatus(cPipeline, &current)
				}
				cPipelineCh <- cPipeline
				close(cPipelineCh)
				break
			}
		}
	}()
	return cPipelineCh, nil
}

func (plController *PipelineController) sendFailedStatus(ctx context.Context, pr *v1.PipelineRun, msg string) {
	_ = plController.MessageBroker.GetQueue().Publish("create-cluster-status", model.PublishMessage{
		Name:           pr.Name,
		Namespace:      pr.Namespace,
		Type:           plController.Input.Type,
		Status:         "Failed",
		HelmFileString: plController.Input.HelmFileString,
	})
}

func (p *PipelineController) GetClusterPipeline(ctx context.Context, pr *v1.PipelineRun) *model.ClusterPipeline {
	tasks := []model.Task{}
	c := &model.ClusterPipeline{}
	pipeline, err := p.TektonClient.Pipelines(p.Input.Namespace).Get(ctx, pr.Spec.PipelineRef.Name, metav1.GetOptions{})
	if err != nil {
		logrus.Error(err)
	}
	if pipeline == nil || pipeline.Spec.Tasks == nil {
		return nil
	}
	for _, task := range pipeline.Spec.Tasks {
		getTask, err := p.TektonClient.Tasks(p.Input.Namespace).Get(ctx, task.TaskRef.Name, metav1.GetOptions{})
		if err != nil {
			logrus.Error(err)
		}
		steps := getTaskSteps(getTask)
		tasks = append(tasks, model.Task{
			Name:     getTask.Name,
			Status:   "Pending",
			Steps:    steps,
			RunAfter: task.RunAfter,
		})
	}
	c.GetCustomPipeline(pr, tasks)
	return c
}

func getTaskSteps(task *v1.Task) []model.Step {
	steps := []model.Step{}
	if task == nil || task.Spec.Steps == nil {
		return steps
	}
	for _, step := range task.Spec.Steps {
		steps = append(steps, model.Step{
			Name:   step.Name,
			Status: "Pending",
		})
	}
	return steps
}
