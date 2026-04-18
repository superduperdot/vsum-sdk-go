// Package vsumsdk is a minimal Go client for the V-Sum public Data API.
//
// The API is hosted at https://api.v-sum.com — read-only, no authentication,
// hypermedia-driven. Clients follow `_links` in responses rather than hard-coding
// URL versioning. See https://v-sum.com/developers for full documentation.
//
// Typical usage:
//
//	client := vsumsdk.NewClient(nil)
//	res, err := client.ListBriefings(context.Background(), &vsumsdk.ListBriefingsOpts{Q: "payments"})
//	if err != nil { log.Fatal(err) }
//	for _, b := range res.Items {
//	    fmt.Println(b.Title, b.Company)
//	}
//
// Override the base URL with VSUM_BASE_URL for local testing.
package vsumsdk
