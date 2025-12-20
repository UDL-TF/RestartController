package controller

import (
	"context"
	"fmt"

	"github.com/UDL-TF/RestartController/pkg/k8s"
	"github.com/robfig/cron/v3"
	"k8s.io/klog/v2"
)

type RestartController struct {
	config    *Config
	k8sClient *k8s.Client
}

type klogAdapter struct{}

func (k klogAdapter) Printf(format string, args ...interface{}) {
	klog.Infof(format, args...)
}

func NewRestartController(config *Config, k8sClient *k8s.Client) *RestartController {
	return &RestartController{
		config:    config,
		k8sClient: k8sClient,
	}
}

func (rc *RestartController) Run(ctx context.Context) error {
	// Create cron with options (add WithSeconds() if you need second-level precision)
	c := cron.New(cron.WithLogger(cron.VerbosePrintfLogger(klogAdapter{})))

	// Add the restart job with error handling
	_, err := c.AddFunc(rc.config.CronExpression, func() {
		klog.Infof("Executing scheduled restart with cron expression: %s", rc.config.CronExpression)
		if err := rc.performRestart(ctx); err != nil {
			klog.Errorf("Failed to perform restart: %v", err)
		}
	})
	if err != nil {
		return fmt.Errorf("invalid cron expression '%s': %w", rc.config.CronExpression, err)
	}

	c.Start()
	defer c.Stop()

	klog.Infof("RestartController started with cron expression: %s", rc.config.CronExpression)

	<-ctx.Done()
	klog.Info("RestartController stopping")

	// Give running jobs time to finish
	stopCtx := c.Stop()
	<-stopCtx.Done()

	return nil
}

func (rc *RestartController) performRestart(ctx context.Context) error {

	pods, err := rc.k8sClient.ListPodsBySelector(ctx, rc.config.PodSelector)
	if err != nil {
		return fmt.Errorf("failed to list pods with selector %s: %w", rc.config.PodSelector, err)
	}

	klog.Infof("Found %d pods to restart", len(pods))

	workloadsRestarted := make(map[string]bool)

	for _, pod := range pods {
		// Get owner of pod, and then restart it
		kind, name, err := rc.k8sClient.GetPodOwner(pod)
		if err != nil {
			return fmt.Errorf("failed to get pod(%s) %s owner and kind: %w", pod.UID, pod.Name, err)
		}

		workloadKey := fmt.Sprintf("%s/%s", kind, name)

		if workloadsRestarted[workloadKey] {
			klog.Warningf("Workload %s is already restarting... skipping", workloadKey)
			continue
		}

		klog.Infof("Restarting workload %s", workloadKey)

		var restartErr error
		switch kind {
		case "Deployment":
			restartErr = rc.k8sClient.RestartDeployment(ctx, name)
		case "StatefulSet":
			restartErr = rc.k8sClient.RestartStatefulSet(ctx, name)
		case "DaemonSet":
			restartErr = rc.k8sClient.RestartDaemonSet(ctx, name)
		case "ReplicaSet":
			restartErr = rc.k8sClient.RestartReplicaSet(ctx, name)
		default:
			klog.Errorf("unsupported workload kind %s on pod(%s) %s", kind, pod.UID, pod.Name)
			continue
		}

		if restartErr != nil {
			klog.Errorf("Failed to restart workload %s: %v", workloadKey, restartErr)
			continue
		}

		workloadsRestarted[workloadKey] = true
		klog.Infof("Successfully restarted workload %s", workloadKey)
	}

	return nil
}
