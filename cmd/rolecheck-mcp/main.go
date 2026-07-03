package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(Version)
		os.Exit(0)
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "rolecheck",
		Version: Version,
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "check_job_posting",
		Description: "Collect ghost-job evidence for a job posting URL: Wayback history, page excerpt, and heuristic signals. Use your own reasoning to produce a final score.",
	}, checkJobPosting)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_wayback_history",
		Description: "Fetch raw Wayback Machine snapshot history for a URL to investigate repost patterns.",
	}, getWaybackHistory)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_company_jobs",
		Description: "List open jobs from a company's Greenhouse, Lever, or Workable public feed.",
	}, listCompanyJobs)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
