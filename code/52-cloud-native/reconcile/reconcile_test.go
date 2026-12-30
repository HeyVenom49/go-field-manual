package main

import "testing"

func readyCount(c *Cluster) int {
	n := 0
	for _, p := range c.pods {
		if p.Ready() {
			n++
		}
	}
	return n
}

// A rolling update must never drop ready capacity below Replicas
// (maxUnavailable 0) or run more than Replicas+MaxSurge pods.
func TestRollingUpdateKeepsCapacity(t *testing.T) {
	c := &Cluster{}
	d := Desired{Replicas: 3, Image: "v1", MaxSurge: 1}
	for range 3 { // initial rollout until ready
		Reconcile(d, c)
		for _, p := range c.pods {
			p.Age++
		}
	}
	d.Image = "v2"
	for tick := range 30 {
		Reconcile(d, c)
		if r := readyCount(c); r < d.Replicas {
			t.Fatalf("tick %d: only %d ready, want >= %d: %v", tick, r, d.Replicas, c)
		}
		if len(c.pods) > d.Replicas+d.MaxSurge {
			t.Fatalf("tick %d: %d pods, max %d", tick, len(c.pods), d.Replicas+d.MaxSurge)
		}
		for _, p := range c.pods {
			p.Age++
		}
	}
	for _, p := range c.pods {
		if p.Image != "v2" {
			t.Fatalf("rollout did not finish: %v", c)
		}
	}
}

// Reconcile is idempotent: in the desired state, it does nothing.
func TestReconcileInSyncDoesNothing(t *testing.T) {
	c := &Cluster{}
	d := Desired{Replicas: 2, Image: "v1", MaxSurge: 1}
	Reconcile(d, c)
	for _, p := range c.pods {
		p.Age = 5
	}
	if acts := Reconcile(d, c); len(acts) != 0 {
		t.Fatalf("in sync but acted: %v", acts)
	}
}

func TestScaleDown(t *testing.T) {
	c := &Cluster{}
	d := Desired{Replicas: 4, Image: "v1", MaxSurge: 1}
	Reconcile(d, c)
	d.Replicas = 2
	Reconcile(d, c)
	if len(c.pods) != 2 {
		t.Fatalf("want 2 pods, got %v", c)
	}
}
