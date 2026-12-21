package composeapi

import (
	"encoding/json"
	"testing"
)

func TestContainerSummaryDecodesComposeJSON(t *testing.T) {
	var c ContainerSummary
	in := `{"ID":"abc","Name":"app","Image":"img:1","State":"running","Publishers":[{"URL":"0.0.0.0"}]}`
	if err := json.Unmarshal([]byte(in), &c); err != nil {
		t.Fatal(err)
	}
	if c.ID != "abc" || c.Name != "app" || c.Image != "img:1" || c.State != "running" {
		t.Fatalf("unexpected: %+v", c)
	}
}
