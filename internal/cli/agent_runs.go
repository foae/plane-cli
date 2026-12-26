package cli

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"
)

func agentRunHandlers() map[string]handler {
	handlers := make(map[string]handler)
	families := map[string][]string{
		"agent-run":          {"list", "get", "create", "update", "stop"},
		"agent-run-activity": {"list", "list-workspace", "get", "create"},
	}
	for family, actions := range families {
		for _, action := range actions {
			handlers[family+"-"+action] = func(cmd *cobra.Command, _ []string, input map[string]any) error {
				flags := input["flags"].(map[string]any)
				segments := []string{"api", "v2", "workspaces", flags["workspace"].(string), "runs"}
				if family == "agent-run-activity" {
					if action == "list-workspace" {
						segments = append(segments, "activities")
					} else {
						segments = append(segments, flags["run"].(string), "activities")
					}
				}
				switch action {
				case "get", "update", "stop":
					segments = append(segments, flags["id"].(string))
				}
				method := http.MethodGet
				switch action {
				case "create":
					method = http.MethodPost
				case "update":
					method = http.MethodPatch
				case "stop":
					method = http.MethodPost
					segments = append(segments, "stop")
				}
				query := url.Values{}
				if values, ok := input["query"].(map[string]any); ok {
					for key, value := range values {
						query.Set(key, fmt.Sprint(value))
					}
				}
				body, err := resourceBody(cmd, input)
				if err != nil {
					return err
				}
				return apiRequest(cmd, method, segments, query, body, action == "stop")
			}
		}
	}
	return handlers
}
