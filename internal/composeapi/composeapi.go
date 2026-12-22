// Package composeapi holds the few response types the CLI reads from the
// app-management API. They replace docker/compose api types (x-go-type in
// specs/app_management.yaml) so the CLI does not link docker/compose/moby.
package composeapi

// ContainerSummary mirrors the JSON of compose api.ContainerSummary (v2.16).
type ContainerSummary struct {
	ID       string
	Name     string
	Image    string
	Command  string
	Project  string
	Service  string
	State    string
	Health   string
	ExitCode int
}
