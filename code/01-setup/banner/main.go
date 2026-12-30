// A service prints a startup banner: name, version and the port it listens on.
package main

import "fmt"

const (
	serviceName = "orders-api"
	version     = "1.4.2"
)

func main() {
	port := 8080
	fmt.Printf("%s v%s starting on :%d\n", serviceName, version, port)
	fmt.Println("ready to accept requests")
}
