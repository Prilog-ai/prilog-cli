package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFindBugs(t *testing.T) {
	for _, tc := range []struct {
		name              string
		service, multiple bool
		choice            string
		status            int
		want              string
	}{
		{"saved", false, false, "", 202, "Scan run-id (queued)"},
		{"service", true, true, testProjectB, 202, `"scan_id":"run-id"`},
		{"ambiguous", false, true, "", 0, "--connection-id"},
		{"unknown", false, false, testProjectA, 0, "--connection-id"},
		{"quota", true, false, "", 429, "monthly limit"},
		{"denied", false, false, "", 403, "write_required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PRILOG_CONFIG_DIR", t.TempDir())
			t.Setenv("PRILOG_ACCESS_TOKEN", "")
			token := "saved"
			args := []string{"find-bugs"}
			if tc.service {
				token = "fixture"
				t.Setenv("PRILOG_ACCESS_TOKEN", token)
				args = []string{"--json", "--project-id", testProjectA, "find-bugs"}
			}
			if tc.choice != "" {
				args = append(args, "--connection-id", tc.choice)
			}
			posts := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("X-Prilog-Project-ID") != testProjectA {
					t.Error("wrong credentials or project")
				}
				switch r.Method + " " + r.URL.RequestURI() {
				case "GET /service-connections?purpose=find-bugs":
					targets := []scanTarget{{testProjectB, "acme/api", "main"}}
					if tc.multiple {
						targets = append(targets, scanTarget{testProjectA, "acme/web", "main"})
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"project_id": testProjectA, "scan_targets": targets})
				case "POST /service-connections/" + testProjectB + "/codebase-scan":
					posts++
					if tc.status == 0 {
						t.Error("unexpected scan")
						return
					}
					w.WriteHeader(tc.status)
					if tc.status != 202 {
						_, _ = fmt.Fprint(w, `{"error":"`+tc.want+`"}`)
						return
					}
					_ = json.NewEncoder(w).Encode(scanReceipt{ScanID: "run-id", ProjectID: testProjectA, ConnectionID: testProjectB, Status: "queued", Repository: "acme/api", Branch: "main", ReviewURL: "https://example.test/?view=bugs"})
				default:
					t.Errorf("unexpected path %s", r.URL)
				}
			}))
			defer server.Close()
			t.Setenv("PRILOG_API_URL", server.URL)
			project := testProjectA
			if tc.service {
				project = testProjectB
			}
			if err := saveGlobalConfig(globalConfig{APIURL: server.URL, ProjectID: project, AccessToken: "saved", ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			err := runWithIO(args, nil, &out, nil)
			if (err == nil) != (tc.status == 202) || !strings.Contains(fmt.Sprint(err)+out.String(), tc.want) || (tc.status == 0 && posts != 0) || (tc.status != 0 && posts != 1) {
				t.Fatalf("posts=%d output=%s err=%v", posts, out.String(), err)
			}
			if tc.service && err == nil && !json.Valid(out.Bytes()) {
				t.Fatal("invalid JSON")
			}
		})
	}
}

func TestFindBugsBeforeAuth(t *testing.T) {
	t.Setenv("PRILOG_CONFIG_DIR", t.TempDir())
	t.Setenv("PRILOG_ACCESS_TOKEN", "fixture")
	var out bytes.Buffer
	if err := runWithIO([]string{"find-bugs", "--help"}, nil, &out, nil); err != nil || !strings.Contains(out.String(), "monthly") {
		t.Fatalf("help: %s %v", out.String(), err)
	}
	for _, args := range [][]string{{"find-bugs"}, {"find-bugs", "--connection-id", "bad"}, {"find-bugs", "extra"}} {
		if err := runWithIO(args, nil, &out, nil); err == nil {
			t.Fatal("unexpected success")
		}
	}
}
