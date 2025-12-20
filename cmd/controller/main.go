package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/UDL-TF/RestartController/internal/controller"
	"github.com/UDL-TF/RestartController/pkg/k8s"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"
)

func main() {
	klog.InitFlags(nil)

	config := controller.NewConfig()

	k8sConfig, err := rest.InClusterConfig()
	if err != nil {
		klog.Fatalf("failed to get in-cluster config: %v", err)
	}

	clientset, err := kubernetes.NewForConfig(k8sConfig)
	if err != nil {
		klog.Fatalf("Failed to create Kubernetes client: %v", err)
	}

	k8sClient := k8s.NewClient(clientset, config.Namespace)

	ctrl := controller.NewRestartController(config, k8sClient)

	// Setup signal handling for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start controller
	go func() {
		if err := ctrl.Run(ctx); err != nil {
			klog.Errorf("Controller error: %v", err)
			cancel()
		}
	}()

	// Wait for shutdown signal
	sig := <-sigChan
	klog.Infof("Received signal %v, shutting down gracefully...", sig)
	cancel()

	klog.Info("Shutdown complete")
}
