# vsum-sdk-go

Minimal Go client for the [V-Sum](https://v-sum.com) public Data API at `https://api.v-sum.com` — read-only, no authentication, hypermedia-driven.

## Install

```bash
go get github.com/superduperdot/vsum-sdk-go
```

Requires Go 1.22+.

## Usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    vsumsdk "github.com/superduperdot/vsum-sdk-go"
)

func main() {
    client := vsumsdk.NewClient(nil)

    res, err := client.ListBriefings(context.Background(), &vsumsdk.ListBriefingsOpts{
        Q:     "payments",
        Limit: 10,
    })
    if err != nil {
        log.Fatal(err)
    }
    for _, b := range res.Results {
        event := ""
        if b.Event != nil {
            event = b.Event.Name
        }
        fmt.Printf("%s — %s (%s)\n", b.Title, b.Company.Name, event)
    }
}
```

## API surface

| Method | Endpoint | Returns |
|---|---|---|
| `Health(ctx)` | `GET /health` | `*HealthResponse` |
| `ListBriefings(ctx, opts)` | `GET /briefings` | `*PaginatedList[Briefing]` |
| `GetBriefing(ctx, slug)` | `GET /briefings/{slug}` | `*BriefingDetail` (with chapters) |
| `ListEvents(ctx)` | `GET /events` | `*PaginatedList[Event]` |
| `GetEvent(ctx, slug)` | `GET /events/{slug}` | `*EventDetail` (with sponsors) |
| `ListCompanies(ctx)` | `GET /companies` | `*PaginatedList[Company]` |
| `GetCompany(ctx, slug)` | `GET /companies/{slug}` | `*CompanyDetail` (with briefings) |
| `ListPeople(ctx)` | `GET /people` | `*PaginatedList[Person]` |
| `GetPerson(ctx, slug)` | `GET /people/{slug}` | `*PersonDetail` (with appearances) |
| `ListInterviews(ctx)` | `GET /interviews` | `*PaginatedList[Interview]` |

`ListBriefingsOpts` supports `Q`, `Event`, `Tag`, `Limit`, `Offset`.

## Error handling

Non-2xx responses return an `*APIError` containing `StatusCode`, `Status`, `URL`, and `Body`. Use `errors.As`:

```go
var apiErr *vsumsdk.APIError
if errors.As(err, &apiErr) {
    fmt.Printf("HTTP %d: %s\n", apiErr.StatusCode, apiErr.Body)
}
```

## Base URL override

Set `VSUM_BASE_URL` to point at a staging or local environment:

```bash
VSUM_BASE_URL=http://localhost:4321 go run .
```

## Hypermedia

Every response includes `_links` with absolute URLs for navigation. The API has no URL versioning — clients evolve by following links rather than hard-coding paths.

## More

- Full API: [v-sum.com/developers](https://v-sum.com/developers)
- OpenAPI spec: [api.v-sum.com/spec.json](https://api.v-sum.com/spec.json)
- Other SDKs: [`vsum-api-client`](https://www.npmjs.com/package/vsum-api-client) (npm), [`vsum-api-client`](https://pypi.org/project/vsum-api-client/) (PyPI)
- MCP server: `https://v-sum.com/mcp`

## License

MIT
