package cli

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"
)

func portfolioDashboardHandlers() map[string]handler {
	handlers := make(map[string]handler)
	families := map[string][]string{
		"dashboard":        {"list", "get", "create", "update", "delete", "copy", "widget-types"},
		"dashboard-widget": {"list", "get", "create", "update", "delete", "chart", "charts"},
	}
	for family, actions := range families {
		for _, action := range actions {
			handlers[family+"-"+action] = func(cmd *cobra.Command, _ []string, input map[string]any) error {
				flags := input["flags"].(map[string]any)
				segments := []string{"api", "v2", "workspaces", flags["workspace"].(string), "dashboards"}
				if family == "dashboard-widget" {
					segments = append(segments, flags["dashboard"].(string), "widgets")
				}
				switch action {
				case "get", "update", "delete", "copy", "chart":
					segments = append(segments, flags["id"].(string))
				}
				method := http.MethodGet
				switch action {
				case "create":
					method = http.MethodPost
				case "update":
					method = http.MethodPatch
				case "delete":
					method = http.MethodDelete
				case "copy":
					method = http.MethodPost
					segments = append(segments, "copy")
				case "widget-types":
					segments = append(segments, "widget-types")
				case "chart":
					segments = append(segments, "chart")
				case "charts":
					segments = append(segments, "charts")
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
				return apiRequest(cmd, method, segments, query, body, action == "delete")
			}
		}
	}
	return handlers
}
