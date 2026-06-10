package screens

import (
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

func TestRenderOpenCodePluginsShowsInstallAndRepoOptions(t *testing.T) {
	out := RenderOpenCodePlugins([]model.OpenCodeCommunityPluginID{model.OpenCodePluginSubAgentStatusline}, 0, false)

	for _, want := range []string{
		"Optional OpenCode Community Plugins",
		"Sub-agent Statusline",
		"SDD Engram Manager",
		"View repo",
		"Continue",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("RenderOpenCodePlugins missing %q; output:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "[x]") || !strings.Contains(out, "[ ]") {
		t.Fatalf("RenderOpenCodePlugins should show selected and unselected checkboxes; output:\n%s", out)
	}
}

func TestRenderOpenCodePluginsShowsUninstallCopy(t *testing.T) {
	out := RenderOpenCodePlugins([]model.OpenCodeCommunityPluginID{model.OpenCodePluginSubAgentStatusline}, 0, true)

	for _, want := range []string{
		"Uninstall OpenCode Community Plugins",
		"unregister and clean up",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("RenderOpenCodePlugins uninstall missing %q; output:\n%s", want, out)
		}
	}
}
