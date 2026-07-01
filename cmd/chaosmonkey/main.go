package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os/signal"
	"path/filepath"
	"syscall"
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
	minAlive := flag.Int("min-alive", 1, "never kill if it would leave fewer running pods than this")
	flag.Parse()

	clientset, err := buildClient()
	if err != nil {
		log.Fatalf("could not build kubernetes client: %v", err)
	}

	log.Printf("chaos monkey online | namespace=%s | interval=%s | dryRun=%v | minAlive=%d",
		*namespace, *interval, *dryRun, *minAlive)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("shutting down, no more chaos")
			return
		case <-ticker.C:
			if err := unleash(clientset, *namespace, *dryRun, *minAlive); err != nil {
				log.Printf("chaos round failed: %v", err)
			}
		}
	}
}

func unleash(clientset *kubernetes.Clientset, namespace string, dryRun bool, minAlive int) error {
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
		log.Println("no eligible victims this round, nothing opted in and running")
		return nil
	}

	if len(candidates) <= minAlive {
		log.Printf("holding fire, only %d running and min-alive is %d", len(candidates), minAlive)
		return nil
	}

	victim := candidates[rand.Intn(len(candidates))]

	if dryRun {
		log.Printf("[dry-run] would kill pod %q, safety is on, skipping", victim.Name)
		return nil
	}

	log.Printf("killing pod %q", victim.Name)
	if err := clientset.CoreV1().Pods(namespace).Delete(ctx, victim.Name, metav1.DeleteOptions{}); err != nil {
		return fmt.Errorf("deleting pod %s: %w", victim.Name, err)
	}

	log.Printf("%q deleted, replicaset should bring it back", victim.Name)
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
