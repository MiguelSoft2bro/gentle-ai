package screens

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/components/opencodeplugin"
)

func TestRenderOpenCodePluginResultShowsUninstallSummary(t *testing.T) {
	out := RenderOpenCodePluginResult([]opencodeplugin.Result{{Changed: true, Files: []string{"/tmp/tui.json"}}}, nil, true, 2)

	for _, want := range []string{
		"plugins uninstalled",
		"1 removed",
		"Removed/updated: /tmp/tui.json",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("RenderOpenCodePluginResult uninstall missing %q; output:\n%s", want, out)
		}
	}
}

func TestRenderOpenCodePluginResultShowsPartialFailureSummary(t *testing.T) {
	out := RenderOpenCodePluginResult([]opencodeplugin.Result{{Changed: true, Files: []string{"/tmp/tui.json"}}}, fmt.Errorf("boom"), true, 2)

	for _, want := range []string{
		"Plugin uninstall failed",
		"2 selected, 1 completed before failure.",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("RenderOpenCodePluginResult partial failure missing %q; output:\n%s", want, out)
		}
	}
}
