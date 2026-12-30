// How a Kubernetes controller thinks: compare desired state with actual
// state, take one step to close the gap, repeat. This simulation runs a
// Deployment-style controller for "shortener" through a rolling update and
// a crashed pod. Everything is in memory and driven by ticks, so it's
// deterministic. Real controllers do the same thing with client-go.
package main

import (
	"fmt"
	"slices"
	"strings"
)

type Desired struct {
	Replicas int
	Image    string
	MaxSurge int // extra pods allowed during an update
}

type Pod struct {
	Name  string
	Image string
	Age   int // ticks since created; ready after 2 (readiness probe passes)
	Dead  bool
}

func (p Pod) Ready() bool { return !p.Dead && p.Age >= 2 }

type Cluster struct {
	pods []*Pod
	next int
}

func (c *Cluster) create(image string) string {
	c.next++
	name := fmt.Sprintf("shortener-%d", c.next)
	c.pods = append(c.pods, &Pod{Name: name, Image: image})
	return name
}

func (c *Cluster) remove(name string) {
	c.pods = slices.DeleteFunc(c.pods, func(p *Pod) bool { return p.Name == name })
}

// Reconcile looks at the whole current state (level-triggered, not "what
// event happened") and returns the actions it took. It's idempotent:
// running it when nothing is wrong does nothing.
func Reconcile(d Desired, c *Cluster) []string {
	var actions []string
	// 1. Dead pods are replaced (a real kubelet restarts containers; a
	// ReplicaSet replaces pods that are gone).
	for _, p := range slices.Clone(c.pods) {
		if p.Dead {
			c.remove(p.Name)
			actions = append(actions, "remove dead "+p.Name)
		}
	}
	var current, old []*Pod
	readyCurrent := 0
	for _, p := range c.pods {
		if p.Image == d.Image {
			current = append(current, p)
			if p.Ready() {
				readyCurrent++
			}
		} else {
			old = append(old, p)
		}
	}
	// 2. Scale up new pods, never above Replicas+MaxSurge in total.
	for len(current) < d.Replicas && len(c.pods) < d.Replicas+d.MaxSurge {
		name := c.create(d.Image)
		current = append(current, c.pods[len(c.pods)-1])
		actions = append(actions, "create "+name+" ("+d.Image+")")
	}
	// 3. Remove an old pod only when a new one is ready to take its place,
	// so ready capacity never drops below Replicas (maxUnavailable: 0).
	readyTotal := readyCurrent
	for _, p := range old {
		if p.Ready() {
			readyTotal++
		}
	}
	for _, p := range old {
		if readyTotal-1 < d.Replicas {
			break
		}
		c.remove(p.Name)
		if p.Ready() {
			readyTotal--
		}
		actions = append(actions, "remove old "+p.Name)
	}
	// 4. Scale down extra current pods (e.g. after Replicas was lowered).
	for len(current) > d.Replicas {
		p := current[len(current)-1]
		current = current[:len(current)-1]
		c.remove(p.Name)
		actions = append(actions, "scale down "+p.Name)
	}
	return actions
}

func (c *Cluster) String() string {
	var parts []string
	ready := 0
	for _, p := range c.pods {
		state := "starting"
		if p.Ready() {
			state = "ready"
			ready++
		}
		if p.Dead {
			state = "CRASHED"
		}
		parts = append(parts, fmt.Sprintf("%s[%s %s]", strings.TrimPrefix(p.Name, "shortener-"), p.Image, state))
	}
	return fmt.Sprintf("ready %d/%d  %s", ready, len(c.pods), strings.Join(parts, " "))
}

func main() {
	c := &Cluster{}
	d := Desired{Replicas: 3, Image: "v1", MaxSurge: 1}
	// Things that happen to the system, keyed by tick. Everything else is
	// the controller reacting to whatever state it finds.
	events := map[int]func() string{
		0: func() string { return "kubectl apply: replicas=3 image=v1" },
		3: func() string { d.Image = "v2"; return "kubectl set image shortener=v2 (rolling update)" },
		13: func() string {
			c.pods[1].Dead = true
			return c.pods[1].Name + " crashed (OOMKilled)"
		},
	}
	for t := 0; t <= 16; t++ {
		if ev, ok := events[t]; ok {
			fmt.Printf("t=%-2d EVENT  %s\n", t, ev())
		}
		acts := Reconcile(d, c)
		if len(acts) == 0 {
			acts = []string{"(in sync)"}
			if slices.ContainsFunc(c.pods, func(p *Pod) bool { return !p.Ready() }) {
				acts = []string{"(no change: waiting for readiness)"}
			}
		}
		fmt.Printf("t=%-2d act    %s\n", t, strings.Join(acts, "; "))
		fmt.Printf("t=%-2d state  %s\n", t, c)
		for _, p := range c.pods {
			p.Age++
		}
	}
}
