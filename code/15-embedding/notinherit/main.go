// Embedding is composition, not inheritance: there is no virtual dispatch
// from the embedded type back to the outer type.
package main

import "fmt"

type Notifier struct{}

func (Notifier) Channel() string { return "email" }

// Send calls n.Channel(): it always means Notifier.Channel.
func (n Notifier) Send(msg string) string { return "[" + n.Channel() + "] " + msg }

type SMSNotifier struct {
	Notifier
}

// Channel shadows the promoted Notifier.Channel on SMSNotifier...
func (SMSNotifier) Channel() string { return "sms" }

type Logger struct{ Prefix string }
type Metrics struct{ Prefix string }

type Service struct {
	Logger
	Metrics
}

func main() {
	s := SMSNotifier{}
	fmt.Println(s.Channel())          // sms: the outer method wins
	fmt.Println(s.Notifier.Channel()) // email: the embedded one is still reachable
	// ...but Send was promoted from Notifier, and inside it the receiver is a Notifier:
	fmt.Println(s.Send("order shipped")) // [email], not [sms]!

	svc := Service{Logger{"log:"}, Metrics{"metric:"}}
	// fmt.Println(svc.Prefix) // compile error: ambiguous selector svc.Prefix
	fmt.Println(svc.Logger.Prefix, svc.Metrics.Prefix)
}
