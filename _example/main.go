// Example: list briefings matching "payments" and print titles.
//
// Run:
//
//	cd _example && go run .
package main

import (
	"context"
	"fmt"
	"log"

	vsumsdk "github.com/superduperdot/vsum-sdk-go"
)

func main() {
	client := vsumsdk.NewClient(nil)

	ctx := context.Background()
	health, err := client.Health(ctx)
	if err != nil {
		log.Fatalf("health: %v", err)
	}
	fmt.Printf("health: %s\n", health.Status)

	res, err := client.ListBriefings(ctx, &vsumsdk.ListBriefingsOpts{Q: "payments", Limit: 5})
	if err != nil {
		log.Fatalf("list briefings: %v", err)
	}
	fmt.Printf("matched %d briefings (showing %d):\n", res.Total, res.Count)
	for _, b := range res.Results {
		fmt.Printf("  %s — %s\n", b.Title, b.Company.Name)
	}
}
