package main

import (
	"context"
	"fmt"
	"log"
	"os"

	tsuga "github.com/tsuga-dev/tsuga-go-sdk"
)

func main() {
	apiKey := os.Getenv("TSUGA_OPERATION_API_KEY")
	if apiKey == "" {
		log.Fatal("TSUGA_OPERATION_API_KEY environment variable is required")
	}

	configuration := tsuga.NewConfiguration()
	client := tsuga.NewAPIClient(configuration)

	auth := context.WithValue(context.Background(), tsuga.ContextAccessToken, apiKey)

	// 1. Create a Team
	createReq := tsuga.NewCreateTeamRequest("SRE Team", "public")
	createReq.SetDescription("Site Reliability Engineering")

	teamResp, _, err := client.TeamsAPI.CreateTeam(auth).CreateTeamRequest(*createReq).Execute()
	if err != nil {
		log.Fatalf("Error creating team: %v\n", err)
	}

	team := teamResp.GetData()
	fmt.Printf("Created team: %s (ID: %s)\n", team.GetName(), team.GetId())

	// 2. List Teams
	listResp, _, err := client.TeamsAPI.ListTeams(auth).Execute()
	if err != nil {
		log.Fatalf("Error listing teams: %v\n", err)
	}

	fmt.Printf("Total teams found: %d\n", len(listResp.GetData()))
	for _, t := range listResp.GetData() {
		fmt.Printf("- %s\n", t.GetName())
	}
}
