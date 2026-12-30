// A real controller's skeleton with client-go (k8s.io/client-go). Shown for
// reference: it needs a cluster and the client-go module, so the guide does
// not build or run it (it lives in testdata/, which the go tool ignores).
package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	appslisters "k8s.io/client-go/listers/apps/v1"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/util/workqueue"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()

	cfg, err := rest.InClusterConfig() // uses the pod's service account
	if err != nil {
		panic(err)
	}
	client := kubernetes.NewForConfigOrDie(cfg)

	// An informer watches the API server and keeps a local cache, so the
	// controller reads from memory instead of hammering the API.
	factory := informers.NewSharedInformerFactory(client, 10*time.Minute)
	deployments := factory.Apps().V1().Deployments()

	// Events only enqueue a key; the worker reconciles whatever the current
	// state is (level-triggered), and failures are retried with backoff.
	queue := workqueue.NewTypedRateLimitingQueue(workqueue.DefaultTypedControllerRateLimiter[string]())
	enqueue := func(obj any) {
		if key, err := cache.MetaNamespaceKeyFunc(obj); err == nil {
			queue.Add(key)
		}
	}
	deployments.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    enqueue,
		UpdateFunc: func(_, obj any) { enqueue(obj) },
		DeleteFunc: enqueue,
	})

	factory.Start(ctx.Done())
	cache.WaitForCacheSync(ctx.Done(), deployments.Informer().HasSynced)

	go func() { <-ctx.Done(); queue.ShutDown() }()
	for {
		key, shutdown := queue.Get()
		if shutdown {
			return
		}
		if err := reconcile(ctx, deployments.Lister(), key); err != nil {
			slog.Error("reconcile failed, retrying", "key", key, "err", err)
			queue.AddRateLimited(key)
		} else {
			queue.Forget(key)
		}
		queue.Done(key)
	}
}

func reconcile(ctx context.Context, lister appslisters.DeploymentLister, key string) error {
	ns, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return nil // malformed key: retrying won't help
	}
	d, err := lister.Deployments(ns).Get(name) // from the local cache
	if apierrors.IsNotFound(err) {
		return nil // deleted: clean up anything we created for it, then done
	}
	if err != nil {
		return err
	}
	// Compare d.Spec (desired) with what exists, create/update/delete the
	// difference through the client, then write d.Status. Never assume the
	// previous event: always work from the current state.
	_ = d
	return nil
}
