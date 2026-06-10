package screens

import (
	"fmt"
	"strings"

	"github.com/gentleman-programming/gentle-ai/internal/components/opencodeplugin"
	"github.com/gentleman-programming/gentle-ai/internal/tui/styles"
)

func RenderOpenCodePluginResult(results []opencodeplugin.Result, err error, uninstall bool, selectedCount int) string {
	var b strings.Builder

	b.WriteString(styles.TitleStyle.Render("OpenCode Community Plugins"))
	b.WriteString("\n\n")

	actionLabel := "registration"
	successLabel := "registered"
	fileLabel := "Updated: "
	summaryLabel := "updated"
	if uninstall {
		actionLabel = "uninstall"
		successLabel = "uninstalled"
		fileLabel = "Removed/updated: "
		summaryLabel = "removed"
	}

	completed := len(results)
	if selectedCount == 0 {
		selectedCount = completed
	}

	if err != nil {
		b.WriteString(styles.ErrorStyle.Render(fmt.Sprintf("Plugin %s failed", actionLabel)))
		b.WriteString("\n")
		b.WriteString(styles.SubtextStyle.Render(err.Error()))
		b.WriteString("\n")
		b.WriteString(styles.SubtextStyle.Render(fmt.Sprintf("%d selected, %d completed before failure.", selectedCount, completed)))
		b.WriteString("\n\n")
	} else if selectedCount == 0 {
		b.WriteString(styles.WarningStyle.Render("No plugins selected."))
		b.WriteString("\n\n")
	} else {
		changed := 0
		files := map[string]bool{}
		for _, result := range results {
			if result.Changed {
				changed++
			}
			for _, file := range result.Files {
				files[file] = true
			}
		}

		b.WriteString(styles.SuccessStyle.Render(fmt.Sprintf("✓ OpenCode community plugins %s", successLabel)))
		b.WriteString("\n")
		b.WriteString(styles.SubtextStyle.Render(fmt.Sprintf("%d selected, %d %s. Restart/reload OpenCode so it refreshes plugins.", selectedCount, changed, summaryLabel)))
		b.WriteString("\n")
		for file := range files {
			b.WriteString(styles.SubtextStyle.Render(fileLabel + file))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	b.WriteString(styles.SelectedStyle.Render("> Return to menu"))
	b.WriteString("\n\n")
	b.WriteString(styles.HelpStyle.Render("enter: return to menu • q: quit"))

	return styles.FrameStyle.Render(b.String())
}
