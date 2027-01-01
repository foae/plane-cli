package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/foae/plane-cli/v2/internal/spec"
)

func TestUpstreamSync210Requests(t *testing.T) {
	catalog, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		id           string
		version      string
		cmd          []string
		flags        []string
		method       string
		path         string
		body         string
		status       int
		emptyBody    bool
		destructive  bool
		isDownload   bool
		createUpload bool
	}{
		{id: "v1.issue.reorder-issue", version: "v1", cmd: []string{"work-item", "reorder"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "POST", path: "/api/v1/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-items/11111111-1111-4111-8111-111111111111/reorder/", body: "{\"prev_id\": \"11111111-1111-4111-8111-111111111111\"}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-items.get-work-item-audiences", version: "v2", cmd: []string{"work-item", "audiences", "get"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-items/11111111-1111-4111-8111-111111111111/audiences/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-items.reorder-work-item", version: "v2", cmd: []string{"work-item", "reorder"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "POST", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-items/11111111-1111-4111-8111-111111111111/reorder/", body: "{\"prev_id\": \"11111111-1111-4111-8111-111111111111\"}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-items.update-work-item-audiences", version: "v2", cmd: []string{"work-item", "audiences", "update"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-items/11111111-1111-4111-8111-111111111111/audiences/", body: "{\"add\": [\"11111111-1111-4111-8111-111111111111\"]}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.workspaces.get-workspace", version: "v2", cmd: []string{"workspace", "get"}, flags: []string{"--workspace", "acme"}, method: "GET", path: "/api/v2/workspaces/acme/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-dependencies.create-work-item-dependency", version: "v2", cmd: []string{"work-item-dependency", "create"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--work-item", "11111111-1111-4111-8111-111111111111"}, method: "POST", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-items/11111111-1111-4111-8111-111111111111/dependencies/", body: "{\"relation_type\": \"sample\", \"work_item_ids\": [\"11111111-1111-4111-8111-111111111111\"]}", status: 201, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-dependencies.delete-work-item-dependency", version: "v2", cmd: []string{"work-item-dependency", "delete"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--work-item", "11111111-1111-4111-8111-111111111111", "--related-work-item", "22222222-2222-4222-8222-222222222222"}, method: "DELETE", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-items/11111111-1111-4111-8111-111111111111/dependencies/22222222-2222-4222-8222-222222222222/", body: "", status: 204, emptyBody: true, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.work-item-dependencies.list-work-item-dependencies", version: "v2", cmd: []string{"work-item-dependency", "list"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--work-item", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-items/11111111-1111-4111-8111-111111111111/dependencies/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-relation-definitions.create-work-item-relation-definition", version: "v2", cmd: []string{"work-item-relation-definition", "create"}, flags: []string{"--workspace", "acme"}, method: "POST", path: "/api/v2/workspaces/acme/work-item-relation-definitions/", body: "{\"name\": \"sample\", \"outward\": \"sample\", \"inward\": \"sample\"}", status: 201, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-relation-definitions.delete-work-item-relation-definition", version: "v2", cmd: []string{"work-item-relation-definition", "delete"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "DELETE", path: "/api/v2/workspaces/acme/work-item-relation-definitions/11111111-1111-4111-8111-111111111111/", body: "", status: 204, emptyBody: true, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.work-item-relation-definitions.get-work-item-relation-definition", version: "v2", cmd: []string{"work-item-relation-definition", "get"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/work-item-relation-definitions/11111111-1111-4111-8111-111111111111/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-relation-definitions.list-work-item-relation-definitions", version: "v2", cmd: []string{"work-item-relation-definition", "list"}, flags: []string{"--workspace", "acme"}, method: "GET", path: "/api/v2/workspaces/acme/work-item-relation-definitions/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-relation-definitions.update-work-item-relation-definition", version: "v2", cmd: []string{"work-item-relation-definition", "update"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/work-item-relation-definitions/11111111-1111-4111-8111-111111111111/", body: "{\"name\": \"sample\"}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-relations.create-work-item-relation", version: "v2", cmd: []string{"work-item-relation", "create"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--work-item", "11111111-1111-4111-8111-111111111111"}, method: "POST", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-items/11111111-1111-4111-8111-111111111111/relations/", body: "{\"relation_definition_id\": \"11111111-1111-4111-8111-111111111111\", \"direction\": \"sample\", \"work_item_ids\": [\"11111111-1111-4111-8111-111111111111\"]}", status: 201, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-relations.delete-work-item-relation", version: "v2", cmd: []string{"work-item-relation", "delete"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--work-item", "11111111-1111-4111-8111-111111111111", "--related-work-item", "22222222-2222-4222-8222-222222222222"}, method: "DELETE", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-items/11111111-1111-4111-8111-111111111111/relations/22222222-2222-4222-8222-222222222222/", body: "", status: 204, emptyBody: true, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.work-item-relations.list-work-item-relations", version: "v2", cmd: []string{"work-item-relation", "list"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--work-item", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-items/11111111-1111-4111-8111-111111111111/relations/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-worklogs.list-project-worklogs", version: "v2", cmd: []string{"work-item-worklog", "list-project"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/worklogs/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-worklogs.list-workspace-worklogs", version: "v2", cmd: []string{"work-item-worklog", "list-workspace"}, flags: []string{"--workspace", "acme"}, method: "GET", path: "/api/v2/workspaces/acme/worklogs/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-types.get-work-item-type-audiences", version: "v2", cmd: []string{"work-item-type", "audiences", "get"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-item-types/11111111-1111-4111-8111-111111111111/audiences/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.work-item-types.remove-imported-work-item-types", version: "v2", cmd: []string{"work-item-type", "remove-imported"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111"}, method: "DELETE", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-item-types/import/", body: "{\"work_item_types\": [\"11111111-1111-4111-8111-111111111111\"]}", status: 200, emptyBody: true, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.work-item-types.update-work-item-type-audiences", version: "v2", cmd: []string{"work-item-type", "audiences", "update"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/work-item-types/11111111-1111-4111-8111-111111111111/audiences/", body: "{\"add\": [\"11111111-1111-4111-8111-111111111111\"]}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.workspace-work-item-types.get-workspace-work-item-type-audiences", version: "v2", cmd: []string{"workspace-work-item-type", "audiences", "get"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/work-item-types/11111111-1111-4111-8111-111111111111/audiences/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.workspace-work-item-types.update-workspace-work-item-type-audiences", version: "v2", cmd: []string{"workspace-work-item-type", "audiences", "update"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/work-item-types/11111111-1111-4111-8111-111111111111/audiences/", body: "{\"add\": [\"11111111-1111-4111-8111-111111111111\"]}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.project-page-attachments.create-project-page-attachment", version: "v2", cmd: []string{"project-page-attachment", "create-upload"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--page", "11111111-1111-4111-8111-111111111111"}, method: "POST", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/pages/11111111-1111-4111-8111-111111111111/attachments/", body: "{\"name\": \"sample\", \"size\": 10}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: true},
		{id: "v2.project-page-attachments.delete-project-page-attachment", version: "v2", cmd: []string{"project-page-attachment", "delete"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--page", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "DELETE", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/pages/11111111-1111-4111-8111-111111111111/attachments/11111111-1111-4111-8111-111111111111/", body: "", status: 204, emptyBody: true, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.project-page-attachments.download-project-page-attachment", version: "v2", cmd: []string{"project-page-attachment", "download"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--page", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/pages/11111111-1111-4111-8111-111111111111/attachments/11111111-1111-4111-8111-111111111111/download/", body: "", status: 302, emptyBody: false, destructive: false, isDownload: true, createUpload: false},
		{id: "v2.project-page-attachments.get-project-page-attachment", version: "v2", cmd: []string{"project-page-attachment", "get"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--page", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/pages/11111111-1111-4111-8111-111111111111/attachments/11111111-1111-4111-8111-111111111111/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.project-page-attachments.list-project-page-attachments", version: "v2", cmd: []string{"project-page-attachment", "list"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--page", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/pages/11111111-1111-4111-8111-111111111111/attachments/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.project-page-attachments.update-project-page-attachment", version: "v2", cmd: []string{"project-page-attachment", "confirm-upload"}, flags: []string{"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--page", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/pages/11111111-1111-4111-8111-111111111111/attachments/11111111-1111-4111-8111-111111111111/", body: "{\"is_uploaded\": true}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboard-widgets.create-dashboard-widget", version: "v2", cmd: []string{"dashboard", "widget", "create"}, flags: []string{"--workspace", "acme", "--dashboard", "11111111-1111-4111-8111-111111111111"}, method: "POST", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/widgets/", body: "{\"name\": \"sample\", \"chart_type\": \"sample\", \"chart_model\": \"sample\"}", status: 201, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboard-widgets.delete-dashboard-widget", version: "v2", cmd: []string{"dashboard", "widget", "delete"}, flags: []string{"--workspace", "acme", "--dashboard", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "DELETE", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/widgets/11111111-1111-4111-8111-111111111111/", body: "", status: 204, emptyBody: true, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.dashboard-widgets.get-dashboard-widget-chart", version: "v2", cmd: []string{"dashboard", "widget", "chart"}, flags: []string{"--workspace", "acme", "--dashboard", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/widgets/11111111-1111-4111-8111-111111111111/chart/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboard-widgets.get-dashboard-widget-charts", version: "v2", cmd: []string{"dashboard", "widget", "charts"}, flags: []string{"--workspace", "acme", "--dashboard", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/widgets/charts/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboard-widgets.get-dashboard-widget", version: "v2", cmd: []string{"dashboard", "widget", "get"}, flags: []string{"--workspace", "acme", "--dashboard", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/widgets/11111111-1111-4111-8111-111111111111/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboard-widgets.list-dashboard-widgets", version: "v2", cmd: []string{"dashboard", "widget", "list"}, flags: []string{"--workspace", "acme", "--dashboard", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/widgets/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboard-widgets.update-dashboard-widget", version: "v2", cmd: []string{"dashboard", "widget", "update"}, flags: []string{"--workspace", "acme", "--dashboard", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/widgets/11111111-1111-4111-8111-111111111111/", body: "{\"name\": \"sample\"}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboards.copy-dashboard", version: "v2", cmd: []string{"dashboard", "copy"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "POST", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/copy/", body: "{\"name\": \"sample\"}", status: 201, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboards.create-dashboard", version: "v2", cmd: []string{"dashboard", "create"}, flags: []string{"--workspace", "acme"}, method: "POST", path: "/api/v2/workspaces/acme/dashboards/", body: "{\"name\": \"sample\"}", status: 201, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboards.delete-dashboard", version: "v2", cmd: []string{"dashboard", "delete"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "DELETE", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/", body: "", status: 204, emptyBody: true, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.dashboards.get-dashboard", version: "v2", cmd: []string{"dashboard", "get"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboards.list-dashboards", version: "v2", cmd: []string{"dashboard", "list"}, flags: []string{"--workspace", "acme"}, method: "GET", path: "/api/v2/workspaces/acme/dashboards/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboards.list-widget-types", version: "v2", cmd: []string{"dashboard", "widget-types"}, flags: []string{"--workspace", "acme"}, method: "GET", path: "/api/v2/workspaces/acme/dashboards/widget-types/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.dashboards.update-dashboard", version: "v2", cmd: []string{"dashboard", "update"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/dashboards/11111111-1111-4111-8111-111111111111/", body: "{\"name\": \"sample\"}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.audience-activities.get-audience-activity", version: "v2", cmd: []string{"audience", "activity", "get"}, flags: []string{"--workspace", "acme", "--audience", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/audiences/11111111-1111-4111-8111-111111111111/activities/11111111-1111-4111-8111-111111111111/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.audience-activities.list-audience-activities", version: "v2", cmd: []string{"audience", "activity", "list"}, flags: []string{"--workspace", "acme", "--audience", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/audiences/11111111-1111-4111-8111-111111111111/activities/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.audiences.create-audience", version: "v2", cmd: []string{"audience", "create"}, flags: []string{"--workspace", "acme"}, method: "POST", path: "/api/v2/workspaces/acme/audiences/", body: "{\"name\": \"sample\"}", status: 201, emptyBody: false, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.audiences.delete-audience", version: "v2", cmd: []string{"audience", "delete"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "DELETE", path: "/api/v2/workspaces/acme/audiences/11111111-1111-4111-8111-111111111111/", body: "", status: 204, emptyBody: true, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.audiences.get-audience", version: "v2", cmd: []string{"audience", "get"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/audiences/11111111-1111-4111-8111-111111111111/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.audiences.list-audience-effective-users", version: "v2", cmd: []string{"audience", "effective-users"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/audiences/11111111-1111-4111-8111-111111111111/effective-users/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.audiences.list-audience-work-item-types", version: "v2", cmd: []string{"audience", "work-item-types"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/audiences/11111111-1111-4111-8111-111111111111/work-item-types/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.audiences.list-audience-work-items", version: "v2", cmd: []string{"audience", "work-items"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/audiences/11111111-1111-4111-8111-111111111111/work-items/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.audiences.list-audiences", version: "v2", cmd: []string{"audience", "list"}, flags: []string{"--workspace", "acme"}, method: "GET", path: "/api/v2/workspaces/acme/audiences/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.audiences.update-audience", version: "v2", cmd: []string{"audience", "update"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/audiences/11111111-1111-4111-8111-111111111111/", body: "{\"name\": \"sample\"}", status: 200, emptyBody: false, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.members.update-workspace-member", version: "v2", cmd: []string{"member", "workspace", "update"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/members/11111111-1111-4111-8111-111111111111/", body: "{\"role_id\": \"11111111-1111-4111-8111-111111111111\"}", status: 200, emptyBody: false, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.notifications.mark-all-notifications-read", version: "v2", cmd: []string{"notification", "mark-all-read"}, flags: []string{"--workspace", "acme"}, method: "POST", path: "/api/v2/workspaces/acme/notifications/read/", body: "", status: 200, emptyBody: false, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.notifications.mark-notification-read", version: "v2", cmd: []string{"notification", "mark-read"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "POST", path: "/api/v2/workspaces/acme/notifications/11111111-1111-4111-8111-111111111111/read/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.notifications.mark-notification-unread", version: "v2", cmd: []string{"notification", "mark-unread"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "DELETE", path: "/api/v2/workspaces/acme/notifications/11111111-1111-4111-8111-111111111111/read/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.permission-schemes.create-permission-scheme", version: "v2", cmd: []string{"permission-scheme", "create"}, flags: []string{"--workspace", "acme"}, method: "POST", path: "/api/v2/workspaces/acme/permission-schemes/", body: "{\"name\": \"sample\"}", status: 201, emptyBody: false, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.permission-schemes.update-permission-scheme", version: "v2", cmd: []string{"permission-scheme", "update"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/permission-schemes/11111111-1111-4111-8111-111111111111/", body: "{\"name\": \"sample\"}", status: 200, emptyBody: false, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.roles.create-role", version: "v2", cmd: []string{"role", "create"}, flags: []string{"--workspace", "acme"}, method: "POST", path: "/api/v2/workspaces/acme/roles/", body: "{\"name\": \"sample\"}", status: 201, emptyBody: false, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.roles.update-role", version: "v2", cmd: []string{"role", "update"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/roles/11111111-1111-4111-8111-111111111111/", body: "{\"name\": \"sample\"}", status: 200, emptyBody: false, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.agent-run-activities.create-agent-run-activity", version: "v2", cmd: []string{"agent-run", "activity", "create"}, flags: []string{"--workspace", "acme", "--run", "11111111-1111-4111-8111-111111111111"}, method: "POST", path: "/api/v2/workspaces/acme/runs/11111111-1111-4111-8111-111111111111/activities/", body: "{\"type\": \"sample\"}", status: 201, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.agent-run-activities.get-agent-run-activity", version: "v2", cmd: []string{"agent-run", "activity", "get"}, flags: []string{"--workspace", "acme", "--run", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/runs/11111111-1111-4111-8111-111111111111/activities/11111111-1111-4111-8111-111111111111/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.agent-run-activities.list-agent-run-activities", version: "v2", cmd: []string{"agent-run", "activity", "list"}, flags: []string{"--workspace", "acme", "--run", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/runs/11111111-1111-4111-8111-111111111111/activities/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.agent-run-activities.list-workspace-agent-run-activities", version: "v2", cmd: []string{"agent-run", "activity", "list-workspace"}, flags: []string{"--workspace", "acme"}, method: "GET", path: "/api/v2/workspaces/acme/runs/activities/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.agent-runs.create-agent-run", version: "v2", cmd: []string{"agent-run", "create"}, flags: []string{"--workspace", "acme"}, method: "POST", path: "/api/v2/workspaces/acme/runs/", body: "{\"agent_slug\": \"sample\", \"comment_id\": \"11111111-1111-4111-8111-111111111111\"}", status: 201, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.agent-runs.get-agent-run", version: "v2", cmd: []string{"agent-run", "get"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "GET", path: "/api/v2/workspaces/acme/runs/11111111-1111-4111-8111-111111111111/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.agent-runs.list-agent-runs", version: "v2", cmd: []string{"agent-run", "list"}, flags: []string{"--workspace", "acme"}, method: "GET", path: "/api/v2/workspaces/acme/runs/", body: "", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
		{id: "v2.agent-runs.stop-agent-run", version: "v2", cmd: []string{"agent-run", "stop"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "POST", path: "/api/v2/workspaces/acme/runs/11111111-1111-4111-8111-111111111111/stop/", body: "", status: 200, emptyBody: false, destructive: true, isDownload: false, createUpload: false},
		{id: "v2.agent-runs.update-agent-run", version: "v2", cmd: []string{"agent-run", "update"}, flags: []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"}, method: "PATCH", path: "/api/v2/workspaces/acme/runs/11111111-1111-4111-8111-111111111111/", body: "{\"status\": \"sample\"}", status: 200, emptyBody: false, destructive: false, isDownload: false, createUpload: false},
	}

	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			transportEnv(t)
			t.Setenv("PLANE_CLI_API_KEY", "sync-test-key")

			var storageServer *httptest.Server
			if tc.isDownload {
				storageServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Header.Get("X-Api-Key") != "" || r.Header.Get("Authorization") != "" {
						t.Errorf("credentials leaked to storage host")
					}
					w.Header().Set("Content-Type", "application/octet-stream")
					_, _ = io.WriteString(w, "page-bytes")
				}))
				defer storageServer.Close()
			}

			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Header.Get("X-Api-Key") != "sync-test-key" {
					t.Errorf("missing api key header")
				}
				if tc.isDownload {
					metaPath := strings.TrimSuffix(tc.path, "download/")
					if r.URL.Path == metaPath {
						w.Header().Set("Content-Type", "application/json")
						_, _ = io.WriteString(w, `{"id":"11111111-1111-4111-8111-111111111111","size":10}`)
						return
					}
					if r.Method != http.MethodGet || r.URL.Path != tc.path {
						t.Errorf("got %s %s; want GET %s", r.Method, r.URL.Path, tc.path)
					}
					w.Header().Set("Location", storageServer.URL+"/file.bin")
					w.WriteHeader(http.StatusFound)
					return
				}
				if r.Method != tc.method || r.URL.Path != tc.path {
					t.Errorf("got %s %s; want %s %s", r.Method, r.URL.Path, tc.method, tc.path)
				}
				gotBody, _ := io.ReadAll(r.Body)
				if tc.body == "" {
					if len(gotBody) != 0 {
						t.Errorf("unexpected body: %s", string(gotBody))
					}
				} else if len(gotBody) == 0 {
					t.Errorf("expected non-empty body")
				}
				if tc.emptyBody {
					w.WriteHeader(tc.status)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				if tc.createUpload {
					_, _ = io.WriteString(w, `{"asset_id":"11111111-1111-4111-8111-111111111111","upload_data":{"url":"https://storage.example/up","fields":{"key":"k"}}}`)
					return
				}
				_, _ = io.WriteString(w, `{"id":"11111111-1111-4111-8111-111111111111","ok":true}`)
			}))
			defer server.Close()

			baseArgs := append([]string{}, tc.cmd...)
			baseArgs = append(baseArgs, "--api-version", tc.version, "--base-url", server.URL)
			baseArgs = append(baseArgs, tc.flags...)
			if tc.body != "" {
				bf := filepath.Join(t.TempDir(), "body.json")
				if err := os.WriteFile(bf, []byte(tc.body), 0600); err != nil {
					t.Fatal(err)
				}
				baseArgs = append(baseArgs, "--body-file", bf)
			}
			var dlOut string
			if tc.isDownload {
				dlOut = filepath.Join(t.TempDir(), "out.bin")
				baseArgs = append(baseArgs, "--output-file", dlOut)
			}

			dryArgs := append(append([]string{}, baseArgs...), "--dry-run")
			code, stdout, stderr := invoke(t, catalog, dryArgs, nil)
			if code != 0 {
				t.Fatalf("dry-run exit=%d stderr=%s", code, stderr)
			}
			if calls != 0 {
				t.Fatalf("dry-run sent %d requests", calls)
			}
			if !strings.Contains(stdout, `"dry_run":true`) {
				t.Fatalf("dry-run missing flag in stdout: %s", stdout)
			}

			if tc.destructive {
				code, _, stderr := invoke(t, catalog, baseArgs, nil)
				if code != 2 || !strings.Contains(stderr, "confirmation_required") {
					t.Fatalf("destructive without --yes: exit=%d stderr=%s", code, stderr)
				}
				if calls != 0 {
					t.Fatalf("refused destructive sent %d requests", calls)
				}
			}

			runArgs := append([]string{}, baseArgs...)
			if tc.destructive {
				runArgs = append(runArgs, "--yes")
			}
			code, stdout, stderr = invoke(t, catalog, runArgs, nil)
			if code != 0 {
				t.Fatalf("execute exit=%d stderr=%s stdout=%s", code, stderr, stdout)
			}
			if calls == 0 {
				t.Fatalf("expected at least 1 HTTP call")
			}
			if tc.isDownload {
				got, err := os.ReadFile(dlOut)
				if err != nil || string(got) != "page-bytes" {
					t.Fatalf("downloaded file=%q err=%v", string(got), err)
				}
			} else if tc.emptyBody {
				var env map[string]any
				if err := json.Unmarshal([]byte(stdout), &env); err != nil {
					t.Fatalf("decode stdout: %v", err)
				}
				if env["data"] != nil {
					t.Fatalf("expected null data for empty body, got %v", env["data"])
				}
			}
		})
	}
}

func TestUpstreamSync210ProjectPageAttachmentUpload(t *testing.T) {
	transportEnv(t)
	t.Setenv("PLANE_CLI_API_KEY", "upload-key")
	catalog, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	storageCalls := 0
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		storageCalls++
		if r.Header.Get("X-Api-Key") != "" || r.Header.Get("Authorization") != "" {
			t.Errorf("credentials forwarded to storage")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer storage.Close()

	var methods []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			_, _ = io.WriteString(w, `{"asset_id":"11111111-1111-4111-8111-111111111111","upload_data":{"url":"`+storage.URL+`/up","fields":{"key":"k","policy":"p","x-amz-signature":"s","Content-Type":"text/plain"}},"attachment":{"size":1024}}`)
			return
		}
		_, _ = io.WriteString(w, `{"id":"11111111-1111-4111-8111-111111111111","is_uploaded":true}`)
	}))
	defer api.Close()

	src := filepath.Join(t.TempDir(), "diagram.txt")
	if err := os.WriteFile(src, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{
		"project-page-attachment", "upload",
		"--api-version", "v2",
		"--base-url", api.URL,
		"--workspace", "acme",
		"--project", "11111111-1111-4111-8111-111111111111",
		"--page", "22222222-2222-4222-8222-222222222222",
		"--file", src,
	}
	code, stdout, stderr := invoke(t, catalog, args, nil)
	if code != 0 {
		t.Fatalf("upload exit=%d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if storageCalls != 1 || len(methods) != 2 {
		t.Fatalf("storageCalls=%d apiCalls=%v", storageCalls, methods)
	}
	wantPost := "POST /api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/pages/22222222-2222-4222-8222-222222222222/attachments/"
	wantPatch := "PATCH /api/v2/workspaces/acme/projects/11111111-1111-4111-8111-111111111111/pages/22222222-2222-4222-8222-222222222222/attachments/11111111-1111-4111-8111-111111111111/"
	if methods[0] != wantPost || methods[1] != wantPatch {
		t.Fatalf("unexpected api calls: %v", methods)
	}
}

func TestUpstreamSync210AudienceValidation(t *testing.T) {
	transportEnv(t)
	t.Setenv("PLANE_CLI_API_KEY", "aud-key")
	catalog, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"audiences":[]}`)
	}))
	defer server.Close()

	overlapFile := filepath.Join(t.TempDir(), "overlap.json")
	if err := os.WriteFile(overlapFile, []byte(`{"add":["11111111-1111-4111-8111-111111111111"],"remove":["11111111-1111-4111-8111-111111111111"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	removeFile := filepath.Join(t.TempDir(), "remove.json")
	if err := os.WriteFile(removeFile, []byte(`{"remove":["11111111-1111-4111-8111-111111111111"]}`), 0600); err != nil {
		t.Fatal(err)
	}

	targets := [][]string{
		{"work-item", "audiences", "update", "--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"},
		{"work-item-type", "audiences", "update", "--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--id", "11111111-1111-4111-8111-111111111111"},
		{"workspace-work-item-type", "audiences", "update", "--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"},
	}
	for _, base := range targets {
		args := append(append([]string{}, base...), "--api-version", "v2", "--base-url", server.URL, "--body-file", overlapFile)
		if code, _, stderr := invoke(t, catalog, args, nil); code != 2 || !strings.Contains(stderr, "disjoint") {
			t.Fatalf("overlap %v: exit=%d stderr=%s", base, code, stderr)
		}
		args = append(append([]string{}, base...), "--api-version", "v2", "--base-url", server.URL, "--body-file", removeFile)
		if code, _, stderr := invoke(t, catalog, args, nil); code != 2 || !strings.Contains(stderr, "confirmation_required") {
			t.Fatalf("remove without --yes %v: exit=%d stderr=%s", base, code, stderr)
		}
		args = append(args, "--yes")
		if code, _, stderr := invoke(t, catalog, args, nil); code != 0 {
			t.Fatalf("remove with --yes %v: exit=%d stderr=%s", base, code, stderr)
		}
	}
}

func TestUpstreamSync210ExistingOpAdditions(t *testing.T) {
	transportEnv(t)
	t.Setenv("PLANE_CLI_API_KEY", "add-key")
	catalog, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer server.Close()

	roleBody := filepath.Join(t.TempDir(), "role.json")
	if err := os.WriteFile(roleBody, []byte(`{"role_id":"11111111-1111-4111-8111-111111111111"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := invoke(t, catalog, []string{
		"member", "project", "update", "--api-version", "v2", "--base-url", server.URL,
		"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--id", "22222222-2222-4222-8222-222222222222",
		"--body-file", roleBody, "--yes",
	}, nil); code != 0 {
		t.Fatalf("member project update role_id: exit=%d stderr=%s", code, stderr)
	}

	wlBody := filepath.Join(t.TempDir(), "wl.json")
	if err := os.WriteFile(wlBody, []byte(`{"duration":30,"logged_at":"2026-12-26"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := invoke(t, catalog, []string{
		"work-item-worklog", "create", "--api-version", "v2", "--base-url", server.URL,
		"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--work-item", "22222222-2222-4222-8222-222222222222",
		"--body-file", wlBody,
	}, nil); code != 0 {
		t.Fatalf("worklog create logged_at: exit=%d stderr=%s", code, stderr)
	}
	if code, _, stderr := invoke(t, catalog, []string{
		"work-item-worklog", "update", "--api-version", "v2", "--base-url", server.URL,
		"--workspace", "acme", "--project", "11111111-1111-4111-8111-111111111111", "--work-item", "22222222-2222-4222-8222-222222222222",
		"--id", "33333333-3333-4333-8333-333333333333", "--body-file", wlBody,
	}, nil); code != 0 {
		t.Fatalf("worklog update logged_at: exit=%d stderr=%s", code, stderr)
	}
}

func TestUpstreamSync220Requests(t *testing.T) {
	catalog, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		id          string
		cmd         []string
		flags       []string
		method      string
		path        string
		query       string
		body        string
		status      int
		emptyBody   bool
		destructive bool
	}{
		{
			id:     "v2.page-labels.list-page-labels",
			cmd:    []string{"page-label", "list"},
			flags:  []string{"--workspace", "acme", "--search", "run", "--fields", "id,name"},
			method: "GET",
			path:   "/api/v2/workspaces/acme/pages/labels/",
			query:  "fields=id%2Cname&search=run",
			status: 200,
		},
		{
			id:     "v2.page-labels.get-page-label",
			cmd:    []string{"page-label", "get"},
			flags:  []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111", "--fields", "id,name,color"},
			method: "GET",
			path:   "/api/v2/workspaces/acme/pages/labels/11111111-1111-4111-8111-111111111111/",
			query:  "fields=id%2Cname%2Ccolor",
			status: 200,
		},
		{
			id:     "v2.page-labels.create-page-label",
			cmd:    []string{"page-label", "create"},
			flags:  []string{"--workspace", "acme"},
			method: "POST",
			path:   "/api/v2/workspaces/acme/pages/labels/",
			body:   `{"name":"Runbook","color":"#3f76ff"}`,
			status: 201,
		},
		{
			id:     "v2.page-labels.update-page-label",
			cmd:    []string{"page-label", "update"},
			flags:  []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"},
			method: "PATCH",
			path:   "/api/v2/workspaces/acme/pages/labels/11111111-1111-4111-8111-111111111111/",
			body:   `{"name":"Playbook"}`,
			status: 200,
		},
		{
			id:          "v2.page-labels.delete-page-label",
			cmd:         []string{"page-label", "delete"},
			flags:       []string{"--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"},
			method:      "DELETE",
			path:        "/api/v2/workspaces/acme/pages/labels/11111111-1111-4111-8111-111111111111/",
			status:      204,
			emptyBody:   true,
			destructive: true,
		},
		{
			id:     "v2.workspace-pages.list-workspace-page-labels",
			cmd:    []string{"workspace-page", "label", "list"},
			flags:  []string{"--workspace", "acme", "--id", "22222222-2222-4222-8222-222222222222", "--per-page", "20"},
			method: "GET",
			path:   "/api/v2/workspaces/acme/pages/22222222-2222-4222-8222-222222222222/labels/",
			query:  "per_page=20",
			status: 200,
		},
		{
			id:          "v2.workspace-pages.manage-workspace-page-labels",
			cmd:         []string{"workspace-page", "label", "manage"},
			flags:       []string{"--workspace", "acme", "--id", "22222222-2222-4222-8222-222222222222"},
			method:      "POST",
			path:        "/api/v2/workspaces/acme/pages/22222222-2222-4222-8222-222222222222/labels/",
			body:        `{"add":["11111111-1111-4111-8111-111111111111"],"remove":["33333333-3333-4333-8333-333333333333"]}`,
			status:      200,
			destructive: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			transportEnv(t)
			t.Setenv("PLANE_CLI_API_KEY", "sync-220-key")

			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Header.Get("X-Api-Key") != "sync-220-key" {
					t.Errorf("missing api key header")
				}
				if r.Method != tc.method || r.URL.Path != tc.path {
					t.Errorf("got %s %s; want %s %s", r.Method, r.URL.Path, tc.method, tc.path)
				}
				if r.URL.RawQuery != tc.query {
					t.Errorf("got query %q; want %q", r.URL.RawQuery, tc.query)
				}
				gotBody, _ := io.ReadAll(r.Body)
				if tc.body == "" {
					if len(gotBody) != 0 {
						t.Errorf("unexpected body: %s", string(gotBody))
					}
				} else {
					var gotVal, wantVal any
					if err := json.Unmarshal(gotBody, &gotVal); err != nil {
						t.Errorf("decode received body %q: %v", string(gotBody), err)
					} else if err := json.Unmarshal([]byte(tc.body), &wantVal); err != nil {
						t.Errorf("decode expected body %q: %v", tc.body, err)
					} else if !reflect.DeepEqual(gotVal, wantVal) {
						t.Errorf("body mismatch:\ngot:  %s\nwant: %s", string(gotBody), tc.body)
					}
				}
				if tc.emptyBody {
					w.WriteHeader(tc.status)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, `{"id":"11111111-1111-4111-8111-111111111111","ok":true}`)
			}))
			defer server.Close()

			baseArgs := append([]string{}, tc.cmd...)
			baseArgs = append(baseArgs, "--api-version", "v2", "--base-url", server.URL)
			baseArgs = append(baseArgs, tc.flags...)
			if tc.body != "" {
				bf := filepath.Join(t.TempDir(), "body.json")
				if err := os.WriteFile(bf, []byte(tc.body), 0600); err != nil {
					t.Fatal(err)
				}
				baseArgs = append(baseArgs, "--body-file", bf)
			}

			dryArgs := append(append([]string{}, baseArgs...), "--dry-run")
			code, stdout, stderr := invoke(t, catalog, dryArgs, nil)
			if code != 0 || calls != 0 || !strings.Contains(stdout, `"dry_run":true`) {
				t.Fatalf("dry-run exit=%d calls=%d stdout=%s stderr=%s", code, calls, stdout, stderr)
			}
			wantConfirm := `"requires_confirmation":false`
			if tc.destructive {
				wantConfirm = `"requires_confirmation":true`
			}
			if !strings.Contains(stdout, wantConfirm) {
				t.Fatalf("dry-run expected %s in stdout: %s", wantConfirm, stdout)
			}

			if tc.destructive {
				code, _, stderr := invoke(t, catalog, baseArgs, nil)
				if code != 2 || !strings.Contains(stderr, "confirmation_required") || calls != 0 {
					t.Fatalf("destructive without --yes: exit=%d calls=%d stderr=%s", code, calls, stderr)
				}
			}

			runArgs := append([]string{}, baseArgs...)
			if tc.destructive {
				runArgs = append(runArgs, "--yes")
			}
			code, stdout, stderr = invoke(t, catalog, runArgs, nil)
			if code != 0 || calls != 1 {
				t.Fatalf("execute exit=%d calls=%d stderr=%s stdout=%s", code, calls, stderr, stdout)
			}
			if tc.emptyBody {
				var env map[string]any
				if err := json.Unmarshal([]byte(stdout), &env); err != nil {
					t.Fatalf("decode stdout: %v", err)
				}
				if env["data"] != nil {
					t.Fatalf("expected null data for empty body, got %v", env["data"])
				}
			}
		})
	}
}

func TestUpstreamSync220PageLabelSafeguardsAndPagination(t *testing.T) {
	transportEnv(t)
	t.Setenv("PLANE_CLI_API_KEY", "sync-220-key")
	catalog, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}

	t.Run("manage add-only succeeds without confirmation", func(t *testing.T) {
		var gotPayload map[string]any
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
				t.Errorf("decode body: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"added":["11111111-1111-4111-8111-111111111111"],"removed":[]}`)
		}))
		defer server.Close()

		bf := filepath.Join(t.TempDir(), "add.json")
		if err := os.WriteFile(bf, []byte(`{"add":["11111111-1111-4111-8111-111111111111"]}`), 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{
			"workspace-page", "label", "manage", "--api-version", "v2", "--base-url", server.URL,
			"--workspace", "acme", "--id", "22222222-2222-4222-8222-222222222222", "--body-file", bf,
		}
		code, stdout, stderr := invoke(t, catalog, append(append([]string{}, args...), "--dry-run"), nil)
		if code != 0 || !strings.Contains(stdout, `"requires_confirmation":false`) {
			t.Fatalf("dry-run add-only exit=%d stdout=%s stderr=%s", code, stdout, stderr)
		}
		code, _, stderr = invoke(t, catalog, args, nil)
		if code != 0 {
			t.Fatalf("add-only exit=%d stderr=%s", code, stderr)
		}
		want := map[string]any{"add": []any{"11111111-1111-4111-8111-111111111111"}}
		if !reflect.DeepEqual(gotPayload, want) {
			t.Fatalf("got payload %#v; want %#v", gotPayload, want)
		}
	})

	t.Run("local validation rejects invalid inputs without HTTP", func(t *testing.T) {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls++
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		dir := t.TempDir()
		writeFile := func(name, content string) string {
			p := filepath.Join(dir, name)
			if err := os.WriteFile(p, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			return p
		}
		blankName := writeFile("blank.json", `{"name":"   "}`)
		badUUID := writeFile("bad-uuid.json", `{"add":["not-a-uuid"]}`)
		many := make([]string, 101)
		for i := range many {
			many[i] = `"11111111-1111-4111-8111-111111111111"`
		}
		tooMany := writeFile("too-many.json", `{"add":[`+strings.Join(many, ",")+`]}`)

		invalid := [][]string{
			{"page-label", "create", "--workspace", "acme", "--body-file", blankName},
			{"page-label", "update", "--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111"},
			{"page-label", "update", "--workspace", "acme", "--id", "11111111-1111-4111-8111-111111111111", "--body-file", blankName},
			{"page-label", "list", "--workspace", "acme", "--per-page", "201"},
			{"page-label", "list", "--workspace", "acme", "--offset", "10001"},
			{"page-label", "list", "--workspace", "acme", "--paginate", "bogus"},
			{"page-label", "list", "--workspace", "acme", "--order-by", "bogus"},
			{"workspace-page", "label", "list", "--workspace", "acme", "--id", "not-a-uuid"},
			{"workspace-page", "label", "list", "--workspace", "acme", "--id", "22222222-2222-4222-8222-222222222222", "--per-page", "0"},
			{"workspace-page", "label", "manage", "--workspace", "acme", "--id", "22222222-2222-4222-8222-222222222222"},
			{"workspace-page", "label", "manage", "--workspace", "acme", "--id", "not-a-uuid", "--body-file", badUUID},
			{"workspace-page", "label", "manage", "--workspace", "acme", "--id", "22222222-2222-4222-8222-222222222222", "--body-file", badUUID},
			{"workspace-page", "label", "manage", "--workspace", "acme", "--id", "22222222-2222-4222-8222-222222222222", "--body-file", tooMany},
		}
		for _, args := range invalid {
			full := append(append([]string{}, args...), "--api-version", "v2", "--base-url", server.URL)
			if code, _, _ := invoke(t, catalog, full, nil); code != 2 {
				t.Fatalf("expected exit 2 for %v, got %d", args, code)
			}
		}
		if calls != 0 {
			t.Fatalf("invalid invocations sent %d HTTP requests", calls)
		}
	})

	t.Run("list pagination and retry-on-429 and 402 error", func(t *testing.T) {
		var queries []string
		attempts := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts++
			if attempts == 1 {
				w.Header().Set("Content-Type", "application/problem+json")
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = io.WriteString(w, `{"type":"rate_limited","code":"rate_limited","detail":"slow down"}`)
				return
			}
			queries = append(queries, r.URL.RawQuery)
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("offset") == "" {
				_, _ = io.WriteString(w, `{"data":[{"id":"a","name":"Runbook"}],"next":1,"previous":null,"total_count":2,"pagination":{"style":"offset"}}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":[{"id":"b","name":"Playbook"}],"next":null,"previous":0,"total_count":2,"pagination":{"style":"offset"}}`)
		}))
		defer server.Close()

		code, stdout, stderr := invoke(t, catalog, []string{
			"page-label", "list", "--api-version", "v2", "--base-url", server.URL,
			"--workspace", "acme", "--search", "book", "--fields", "id,name", "--per-page", "1", "--all", "--retry-on-429",
		}, nil)
		if code != 0 {
			t.Fatalf("paginated list exit=%d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if attempts != 3 || len(queries) != 2 {
			t.Fatalf("attempts=%d queries=%v", attempts, queries)
		}
		if !strings.Contains(queries[1], "offset=1") || !strings.Contains(queries[1], "search=book") || !strings.Contains(queries[1], "fields=id%2Cname") {
			t.Fatalf("second page query lost filters: %q", queries[1])
		}
		if !strings.Contains(stdout, `"pages":2`) || !strings.Contains(stdout, `"complete":true`) {
			t.Fatalf("unexpected pagination metadata: %s", stdout)
		}

		gated := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusPaymentRequired)
			_, _ = io.WriteString(w, `{"type":"payment_required","code":"payment_required","detail":"plan required"}`)
		}))
		defer gated.Close()
		code, _, stderr = invoke(t, catalog, []string{
			"page-label", "list", "--api-version", "v2", "--base-url", gated.URL, "--workspace", "acme",
		}, nil)
		if code != 5 || !strings.Contains(stderr, `"upstream_code":"payment_required"`) {
			t.Fatalf("402 handling exit=%d stderr=%s", code, stderr)
		}
	})
}
