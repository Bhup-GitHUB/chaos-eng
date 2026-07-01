package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand"
	"path/filepath"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

const chaosLabel = "chaos.bhupesh.dev/enabled"

func main() {
	namespace := flag.String("namespace", "chaos-demo", "namespace to unleash chaos in")
	interval := flag.Duration("interval", 60*time.Second, "how often to strike")
	dryRun := flag.Bool("dry-run", true, "log the victim instead of actually killing it")
	flag.Parse()

	clientset, err := buildClient()
	if err != nil {
		panic(fmt.Sprintf("could not build kubernetes client: %v", err))
	}

	fmt.Printf("🐒 Chaos Monkey online | namespace=%s | interval=%s | dryRun=%v\n",
		*namespace, *interval, *dryRun)

	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	for range ticker.C {
		if err := unleash(clientset, *namespace, *dryRun); err != nil {
			fmt.Printf("⚠️  chaos round failed: %v\n", err)
		}
	}
}

func unleash(clientset *kubernetes.Clientset, namespace string, dryRun bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pods, err := clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("%s=true", chaosLabel),
	})
	if err != nil {
		return fmt.Errorf("listing pods: %w", err)
	}

	var candidates []corev1.Pod
	for _, p := range pods.Items {
		if p.Status.Phase == corev1.PodRunning && p.DeletionTimestamp == nil {
			candidates = append(candidates, p)
		}
	}

	if len(candidates) == 0 {
		fmt.Println("😴 no eligible victims this round — nothing opted in and running")
		return nil
	}

	victim := candidates[rand.Intn(len(candidates))]

	if dryRun {
		fmt.Printf("🔍 [dry-run] would kill pod %q — safety's on, skipping\n", victim.Name)
		return nil
	}

	fmt.Printf("💥 killing pod %q — let's see if anyone notices\n", victim.Name)
	if err := clientset.CoreV1().Pods(namespace).Delete(ctx, victim.Name, metav1.DeleteOptions{}); err != nil {
		return fmt.Errorf("deleting pod %s: %w", victim.Name, err)
	}

	fmt.Printf("✅ %q gone. The ReplicaSet should heal it now — go watch.\n", victim.Name)
	return nil
}

func buildClient() (*kubernetes.Clientset, error) {
	if cfg, err := rest.InClusterConfig(); err == nil {
		return kubernetes.NewForConfig(cfg)
	}

	kubeconfig := filepath.Join(homedir.HomeDir(), ".kube", "config")
	cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, err
	}
	return kubernetes.NewForConfig(cfg)
}
