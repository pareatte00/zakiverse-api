// Command mcproutes prints what the admin MCP server's search_admin_routes tool
// finds in docs/openapi.json, to check that an AI can find a new route.
//
//	go run ./cmd/mcproutes            routes per domain
//	go run ./cmd/mcproutes card tag   routes matching the words
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/zakiverse/zakiverse-api/core/adminmcp"
)

func main() {
	spec, err := adminmcp.LoadSpec("docs/openapi.json")
	if err != nil {
		log.Fatal(err)
	}
	query := strings.Join(os.Args[1:], " ")
	if strings.TrimSpace(query) == "" {
		for _, d := range spec.Domains() {
			fmt.Printf("%4d  %s\n", d.Routes, d.Domain)
		}
		return
	}
	hits := spec.Search(query, "", 0)
	if len(hits) == 0 {
		log.Fatalf("no admin route matches %q", query)
	}
	for _, h := range hits {
		fmt.Printf("%-36s %-6s %s: %s\n", h.OperationID, h.Method, h.Path, h.Summary)
	}
}
