package cli

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"
)

func triageHandlers() map[string]handler {
	handlers := make(map[string]handler)
	for _, group := range []string{"intake", "recurring-work-item", "work-item-relation", "work-item-dependency", "work-item-relation-definition"} {
		actions := []string{"list", "get", "create", "update", "delete"}
		switch group {
		case "work-item-relation":
			actions = []string{"list", "create", "remove", "delete"}
		case "work-item-dependency":
			actions = []string{"list", "create", "delete"}
		}
		for _, action := range actions {
			handlers[group+"-"+action] = func(cmd *cobra.Command, _ []string, input map[string]any) error {
				flags := input["flags"].(map[string]any)
				path := []string{"api", flags["api-version"].(string), "workspaces", flags["workspace"].(string)}
				switch group {
				case "intake":
					path = append(path, "projects", flags["project"].(string), "intake-issues")
				case "recurring-work-item":
					path = append(path, "projects", flags["project"].(string), "recurring-work-items")
				case "work-item-relation":
					path = append(path, "projects", flags["project"].(string), "work-items", flags["work-item"].(string), "relations")
				case "work-item-dependency":
					path = append(path, "projects", flags["project"].(string), "work-items", flags["work-item"].(string), "dependencies")
				case "work-item-relation-definition":
					path = append(path, "work-item-relation-definitions")
				}
				method := http.MethodGet
				switch action {
				case "get", "update", "delete":
					if group == "work-item-relation" || group == "work-item-dependency" {
						path = append(path, flags["related-work-item"].(string))
					} else {
						path = append(path, flags["id"].(string))
					}
				}
				switch action {
				case "create":
					method = http.MethodPost
				case "update":
					method = http.MethodPatch
				case "delete":
					method = http.MethodDelete
				case "remove":
					method = http.MethodPost
					path = append(path, "remove")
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
				return apiRequest(cmd, method, path, query, body, action == "delete" || action == "remove")
			}
		}
	}
	return handlers
}
