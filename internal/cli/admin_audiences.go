package cli

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/foae/plane-cli/v2/internal/output"
	"github.com/spf13/cobra"
)

func adminAudienceHandlers() map[string]handler {
	handlers := make(map[string]handler)
	families := map[string][]string{
		"audience":          {"list", "get", "create", "update", "delete", "effective-users", "work-items", "work-item-types"},
		"audience-activity": {"list", "get"},
	}
	for family, actions := range families {
		for _, action := range actions {
			handlers[family+"-"+action] = func(cmd *cobra.Command, _ []string, input map[string]any) error {
				flags := input["flags"].(map[string]any)
				segments := []string{"api", "v2", "workspaces", flags["workspace"].(string), "audiences"}
				if family == "audience-activity" {
					segments = append(segments, flags["audience"].(string), "activities")
				}
				if action != "list" && action != "create" {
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
				case "effective-users", "work-items", "work-item-types":
					segments = append(segments, action)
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
				return apiRequest(cmd, method, segments, query, body, method != http.MethodGet)
			}
		}
	}
	return handlers
}

func validateAudiencePatch(cmd *cobra.Command, input map[string]any) (bool, error) {
	fields, ok := input["body"].(map[string]any)
	if !ok {
		return false, nil
	}
	add, _ := fields["add"].([]any)
	remove, _ := fields["remove"].([]any)
	for _, a := range add {
		for _, r := range remove {
			if a == r {
				return false, &output.Error{Code: "usage_error", Message: "Audience add and remove sets must be disjoint", Command: commandName(cmd), Exit: 2}
			}
		}
	}
	return len(remove) != 0, nil
}
