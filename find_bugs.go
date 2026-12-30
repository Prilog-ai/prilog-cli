package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const findBugsHelp = `Usage: prilog [--json] [--project-id <uuid>] find-bugs [--connection-id <uuid>]

Start a functional bug and reliability scan of the selected project's connected
repository and branch. No local files are uploaded. No fixes are requested.
Uses the organization's monthly scan allowance. An active scan is reused.
If several repositories are connected, select a listed --connection-id.
Service account automation with PRILOG_ACCESS_TOKEN requires --project-id.
Returns the scan ID, status and Bugs dashboard link without waiting.`

type scanTarget struct {
	ID         string `json:"id"`
	Repository string `json:"repository"`
	Branch     string `json:"branch"`
}

type scanReceipt struct {
	ScanID       string `json:"scan_id"`
	ProjectID    string `json:"project_id"`
	ConnectionID string `json:"connection_id"`
	Repository   string `json:"repository"`
	Branch       string `json:"branch"`
	Status       string `json:"status"`
	ReviewURL    string `json:"review_url"`
	Reused       bool   `json:"reused"`
}

func (c *cli) findBugs(args []string) error {
	fs := flag.NewFlagSet("find-bugs", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	selected := fs.String("connection-id", "", "Service connection UUID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || (fs.NFlag() > 0 && !validProjectID(*selected)) {
		return errors.New("usage: prilog find-bugs [--connection-id <uuid>]")
	}
	if strings.TrimSpace(os.Getenv("PRILOG_ACCESS_TOKEN")) != "" && c.projectID == "" {
		return errors.New("find-bugs requires --project-id <uuid> before the command for service accounts")
	}
	if err := c.ensureAuth(); err != nil {
		return err
	}
	c.projectID = c.requestProjectID()
	var targets struct {
		ProjectID   string       `json:"project_id"`
		Connections []scanTarget `json:"scan_targets"`
	}
	ctx := context.Background()
	if err := c.doJSON(ctx, http.MethodGet, "/service-connections?purpose=find-bugs", nil, true, &targets); err != nil {
		return err
	}
	// Pin the project resolved during discovery even if another CLI switches defaults.
	if !validProjectID(targets.ProjectID) || (c.projectID != "" && !strings.EqualFold(c.projectID, targets.ProjectID)) || targets.Connections == nil {
		return errors.New("cannot confirm scan targets for this project with the configured Prilog API")
	}
	c.projectID = targets.ProjectID
	if len(targets.Connections) == 0 {
		return errors.New("no connected repository in this project; connect one in Prilog first")
	}
	var id string
	var choices []string
	for _, conn := range targets.Connections {
		if !validProjectID(conn.ID) {
			return errors.New("invalid service connection returned by Prilog")
		}
		if strings.EqualFold(conn.ID, *selected) || (*selected == "" && len(targets.Connections) == 1) {
			id = conn.ID
		}
		choices = append(choices, fmt.Sprintf("%s (%s) %s", conn.Repository, conn.Branch, conn.ID))
	}
	if id == "" {
		return fmt.Errorf("select a repository with find-bugs --connection-id <uuid>:\n%s", strings.Join(choices, "\n"))
	}
	var receipt scanReceipt
	if err := c.doJSON(ctx, http.MethodPost, "/service-connections/"+id+"/codebase-scan", struct{}{}, true, &receipt); err != nil {
		return err
	}
	if receipt.ScanID == "" || receipt.Status == "" || receipt.ReviewURL == "" || receipt.ProjectID != c.projectID || receipt.ConnectionID != id {
		return errors.New("incomplete scan receipt; check the Bugs dashboard before retrying")
	}
	if c.jsonOutput {
		return c.writeJSON(receipt)
	}
	label := "Scan"
	if receipt.Reused {
		label = "Existing scan"
	}
	c.printf("%s %s (%s)\nRepository: %s (%s)\nBugs: %s\n", label, receipt.ScanID, receipt.Status, receipt.Repository, receipt.Branch, receipt.ReviewURL)
	return nil
}
