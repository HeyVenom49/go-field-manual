// switch: no fall-through by default, cases can list values or be conditions.
package main

import "fmt"

func classify(status int) string {
	switch { // a switch with no tag works like a clean if/else-if chain
	case status >= 500:
		return "server error: retry later"
	case status == 429:
		return "rate limited: back off"
	case status >= 400:
		return "client error: fix the request"
	case status >= 200 && status < 300:
		return "success"
	default:
		return "unexpected"
	}
}

func shippingDays(country string) int {
	switch country {
	case "IN":
		return 2
	case "US", "CA": // several values in one case
		return 5
	default:
		return 10
	}
}

func main() {
	for _, s := range []int{200, 404, 429, 503} {
		fmt.Printf("%d -> %s\n", s, classify(s))
	}
	fmt.Println("days to CA:", shippingDays("CA"))

	// fallthrough runs the NEXT case body without testing its condition
	switch tier := "gold"; tier {
	case "gold":
		fmt.Println("+ free shipping")
		fallthrough
	case "silver":
		fmt.Println("+ priority support")
	case "bronze":
		fmt.Println("+ newsletter")
	}
}
