package opencodeplugin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gentleman-programming/gentle-ai/internal/components/filemerge"
	"github.com/gentleman-programming/gentle-ai/internal/model"
)

type Definition struct {
	ID          model.OpenCodeCommunityPluginID
	Name        string
	PackageName string
	RepoURL     string
	Owner       string
	Repo        string
	Description string
}

type Result struct {
	Changed bool
	Files   []string
}

var definitions = []Definition{
	{
		ID:          model.OpenCodePluginSubAgentStatusline,
		Name:        "Sub-agent Statusline",
		PackageName: "opencode-subagent-statusline",
		RepoURL:     "https://github.com/Joaquinvesapa/sub-agent-statusline",
		Owner:       "Joaquinvesapa",
		Repo:        "sub-agent-statusline",
		Description: "OpenCode sidebar/statusline for sub-agent activity",
	},
	{
		ID:          model.OpenCodePluginSDDEngramManage,
		Name:        "SDD Engram Manager",
		PackageName: "opencode-sdd-engram-manage",
		RepoURL:     "https://github.com/j0k3r-dev-rgl/sdd-engram-plugin",
		Owner:       "j0k3r-dev-rgl",
		Repo:        "sdd-engram-plugin",
		Description: "OpenCode TUI for SDD profiles and Engram memories",
	},
}

const gentleLogoPluginFile = "gentle-logo.tsx"

const gentleLogoPluginSource = `// @ts-nocheck
/** @jsxImportSource @opentui/solid */
import type { TuiPlugin, TuiThemeCurrent } from "@opencode-ai/plugin/tui"
import { useTerminalDimensions } from "@opentui/solid"
import { createMemo } from "solid-js"

const id = "gentle-logo"

const roseArt = [
  "             ⣠⣾⣷⣶⣦⣤⣤⣄⣠⣄⣀  ⢀⣀⣀",
  "          ⢀⣴⣿⣿⠿⣋⣭⣭⣯⣭⣍⣭⣿⣟⠛⠛⠿⠿⣿⣷⣄",
  "      ⢀⣴⣾⡟⢻⣿⡟⠁⣼⣿⠏⣵⢻⣿⣻⣿⣿⢿⡻⣿⣿⣶⡌⢿⣿⣷⣦⣤⡄",
  "   ⣤⣶⣾⣿⣿⠏ ⠈⢿⣄ ⢹⣏⠠⠟⣾⣿⣿⣿⣿⣿⠷⣏⣼⠟⢡⣿⡟⠋⢻⣿⣿⡄",
  "   ⠈⣿⣿⣿⣿⡆   ⣽⢧⡘⠈⠳⣦⣍⠛⠛⢦⣉⣴⣛⣫⣭⣴⡟⠋  ⣾⣿⣿⡿",
  "   ⢀⠹⣿⣿⣿⣷⣤⡄ ⠋ ⠙⢆ ⣠⠴⠟⠛⣛⣛⣛⠟⠋⠁⠺⡇ ⣀⣴⣿⣿⡟⠁",
  "   ⠈⣀⠈⠛⠷⠿⣿⣿⣷⣤⣀ ⢠⠋   ⠈⠉⠉    ⣠⣴⣥⠾⠛⠉⣰⣿⣷",
  "          ⠹⣯⣝⠛⠛⠷⢶⣤⣤⣀   ⢀⡠⠖⠋⠉⢉⣀⣀⣴⣾⣿⠿⠟⠃ ⠠⠦",
  "⠁       ⠖  ⠘⠻⢿⣦⣄⡀  ⠉⠛⢦⠠⢊⠤⠴⢒⣛⣛⣩⣽⡿⠟⠁⢀⡀",
  "⠲⠶⣦⠴⠶⠶⠶⠶⡶⠶⢶⣤⣄⡀⠨⠭⠽⠟⣓⢦⣀⠈⢇⡥⠖⠛⠋⠉⠉⠉    ⠈  ⢠⡤",
  "  ⠈⢷ ⠐⠂⢤⣽⣄ ⠰⡎⠙⠳⣄⡀ ⠈⢣⠘⢦⠋⣀⡬⠟⠛⠛⠉⢀⣀⣀⣠⡤⠄⠃",
  "   ⠈⢳⣀⡒⠉⠉⣉⠙⡲⣽⣄ ⣏⠳⡄ ⠘⡇ ⡾⠁ ⢀⡤⠖⣻⣿⡏⢡⡎ ⠰⠄",
  "     ⠛⠻⢦⣄⣉⡁⣀⣀⣈⣙⣺⣌⡇⢠⢀⡇⡾  ⣴⣿⡷⠊ ⢲⣠⠟",
  "          ⠈⠉    ⠈⠳⡄⣸⢱⠇⢀⣰⣯⣭⣥⠭⠾⠛⠃",
  "                  ⡷⠡⡯⢖⠉   ⢠⠤",
  "                ⡠⢊⡴⠤⠂⠃ ⠒",
  "             ⢀⡴⢪⠔⣉⠔⠋",
  "               ⠐⠈",
]

const compactArt = ["✦ Gentle AI ✦"]

const Logo = (props: { theme: TuiThemeCurrent }) => {
  const dim = useTerminalDimensions()
  const lines = createMemo(() => {
    const term = dim()
    return term.height >= roseArt.length + 6 && term.width >= 64 ? roseArt : compactArt
  })

  return (
    <box flexDirection="column" alignItems="center">
      {lines().map((line) => (
        <text fg={props.theme.accent}>{line}</text>
      ))}
    </box>
  )
}

const tui: TuiPlugin = async (api) => {
  api.slots.register({
    id,
    order: 100,
    slots: {
      home_logo(ctx) {
        return <Logo theme={ctx.theme.current} />
      },
    },
  })
}

const plugin = { id: "gentle-logo", tui }
export default plugin
`

func Definitions() []Definition {
	out := make([]Definition, len(definitions))
	copy(out, definitions)
	return out
}

func DefinitionFor(id model.OpenCodeCommunityPluginID) (Definition, bool) {
	for _, def := range definitions {
		if def.ID == id {
			return def, true
		}
	}
	return Definition{}, false
}

func Installed(homeDir string) ([]Definition, error) {
	installed := make([]Definition, 0, len(definitions))
	for _, def := range definitions {
		ok, err := isInstalled(homeDir, def)
		if err != nil {
			return nil, err
		}
		if ok {
			installed = append(installed, def)
		}
	}
	return installed, nil
}

func Install(homeDir string, id model.OpenCodeCommunityPluginID) (Result, error) {
	if id == model.OpenCodePluginGentleLogo {
		return installGentleLogo(homeDir)
	}

	def, ok := DefinitionFor(id)
	if !ok {
		return Result{}, fmt.Errorf("unknown OpenCode community plugin %q", id)
	}

	opencodeDir := filepath.Join(homeDir, ".config", "opencode")
	if err := os.MkdirAll(opencodeDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("create OpenCode config dir: %w", err)
	}

	tuiPath := filepath.Join(opencodeDir, "tui.json")
	written, err := ensureTUIPlugin(tuiPath, def.PackageName)
	if err != nil {
		return Result{}, err
	}

	return Result{Changed: written, Files: []string{tuiPath}}, nil
}

func Uninstall(homeDir string, id model.OpenCodeCommunityPluginID) (Result, error) {
	if id == model.OpenCodePluginGentleLogo {
		return uninstallGentleLogo(homeDir)
	}

	def, ok := DefinitionFor(id)
	if !ok {
		return Result{}, fmt.Errorf("unknown OpenCode community plugin %q", id)
	}

	opencodeDir := filepath.Join(homeDir, ".config", "opencode")
	tuiPath := filepath.Join(opencodeDir, "tui.json")
	packageJSONPath := filepath.Join(opencodeDir, "package.json")
	nodeModulePath := filepath.Join(opencodeDir, "node_modules", def.PackageName)
	cachePath := filepath.Join(homeDir, ".cache", "opencode", "packages", def.PackageName+"@latest")

	changed := false
	files := make([]string, 0, 4)

	if removed, err := removeTUIPlugin(tuiPath, def.PackageName); err != nil {
		return Result{}, err
	} else if removed {
		changed = true
		files = append(files, tuiPath)
	}

	if removed, err := removePackageDependency(packageJSONPath, def.PackageName); err != nil {
		return Result{}, err
	} else if removed {
		changed = true
		files = append(files, packageJSONPath)
	}

	if removed, err := removePathIfExists(nodeModulePath); err != nil {
		return Result{}, fmt.Errorf("remove OpenCode node_modules entry %q: %w", nodeModulePath, err)
	} else if removed {
		changed = true
		files = append(files, nodeModulePath)
	}

	if removed, err := removePathIfExists(cachePath); err != nil {
		return Result{}, fmt.Errorf("clear OpenCode package cache %q: %w", cachePath, err)
	} else if removed {
		changed = true
		files = append(files, cachePath)
	}

	return Result{Changed: changed, Files: files}, nil
}

func installGentleLogo(homeDir string) (Result, error) {
	opencodeDir := filepath.Join(homeDir, ".config", "opencode")
	pluginDir := filepath.Join(opencodeDir, "tui-plugins")
	pluginPath := filepath.Join(pluginDir, gentleLogoPluginFile)
	tuiPath := filepath.Join(opencodeDir, "tui.json")

	pluginWrite, err := filemerge.WriteFileAtomic(pluginPath, []byte(gentleLogoPluginSource), 0o644)
	if err != nil {
		return Result{}, fmt.Errorf("write Gentle Logo TUI plugin: %w", err)
	}
	tuiChanged, err := ensureTUIPlugin(tuiPath, pluginPath)
	if err != nil {
		return Result{}, err
	}

	return Result{
		Changed: pluginWrite.Changed || tuiChanged,
		Files:   []string{pluginPath, tuiPath},
	}, nil
}

func uninstallGentleLogo(homeDir string) (Result, error) {
	opencodeDir := filepath.Join(homeDir, ".config", "opencode")
	pluginPath := filepath.Join(opencodeDir, "tui-plugins", gentleLogoPluginFile)
	tuiPath := filepath.Join(opencodeDir, "tui.json")

	changed := false
	files := make([]string, 0, 2)

	if removed, err := removeTUIPlugin(tuiPath, pluginPath); err != nil {
		return Result{}, err
	} else if removed {
		changed = true
		files = append(files, tuiPath)
	}

	if removed, err := removePathIfExists(pluginPath); err != nil {
		return Result{}, fmt.Errorf("remove Gentle Logo TUI plugin %q: %w", pluginPath, err)
	} else if removed {
		changed = true
		files = append(files, pluginPath)
	}

	return Result{Changed: changed, Files: files}, nil
}

func isInstalled(homeDir string, def Definition) (bool, error) {
	opencodeDir := filepath.Join(homeDir, ".config", "opencode")
	if registered, err := hasTUIPlugin(filepath.Join(opencodeDir, "tui.json"), def.PackageName); err != nil {
		return false, err
	} else if registered {
		return true, nil
	}
	if dependency, err := hasPackageDependency(filepath.Join(opencodeDir, "package.json"), def.PackageName); err != nil {
		return false, err
	} else if dependency {
		return true, nil
	}
	if info, err := os.Stat(filepath.Join(opencodeDir, "node_modules", def.PackageName)); err == nil && info.IsDir() {
		return true, nil
	} else if err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("stat OpenCode node_modules entry: %w", err)
	}
	return false, nil
}

func ensureTUIPlugin(path, pkg string) (bool, error) {
	root := map[string]any{"$schema": "https://opencode.ai/tui.json"}
	if data, err := os.ReadFile(path); err == nil && len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, &root); err != nil {
			return false, fmt.Errorf("parse OpenCode TUI config %q: %w", path, err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("read OpenCode TUI config %q: %w", path, err)
	}

	plugins := stringSlice(root["plugin"])
	for _, existing := range plugins {
		if existing == pkg {
			return false, nil
		}
	}
	plugins = append(plugins, pkg)
	root["plugin"] = plugins
	return writeJSON(path, root)
}

func removeTUIPlugin(path, pkg string) (bool, error) {
	root, ok, err := readJSONMap(path, "OpenCode TUI config")
	if err != nil || !ok {
		return false, err
	}

	plugins := stringSlice(root["plugin"])
	filtered := make([]string, 0, len(plugins))
	removed := false
	for _, existing := range plugins {
		if existing == pkg {
			removed = true
			continue
		}
		filtered = append(filtered, existing)
	}
	if !removed {
		return false, nil
	}
	root["plugin"] = filtered
	return writeJSON(path, root)
}

func hasTUIPlugin(path, pkg string) (bool, error) {
	root, ok, err := readJSONMap(path, "OpenCode TUI config")
	if err != nil || !ok {
		return false, err
	}
	for _, existing := range stringSlice(root["plugin"]) {
		if existing == pkg {
			return true, nil
		}
	}
	return false, nil
}

func removePackageDependency(path, pkg string) (bool, error) {
	root, ok, err := readJSONMap(path, "OpenCode package manifest")
	if err != nil || !ok {
		return false, err
	}

	changed := false
	for _, key := range []string{"dependencies", "devDependencies"} {
		section, ok := root[key].(map[string]any)
		if !ok {
			continue
		}
		if _, exists := section[pkg]; exists {
			delete(section, pkg)
			changed = true
		}
		if len(section) == 0 {
			delete(root, key)
		} else {
			root[key] = section
		}
	}
	if !changed {
		return false, nil
	}
	return writeJSON(path, root)
}

func hasPackageDependency(path, pkg string) (bool, error) {
	root, ok, err := readJSONMap(path, "OpenCode package manifest")
	if err != nil || !ok {
		return false, err
	}
	for _, key := range []string{"dependencies", "devDependencies"} {
		section, ok := root[key].(map[string]any)
		if !ok {
			continue
		}
		if _, exists := section[pkg]; exists {
			return true, nil
		}
	}
	return false, nil
}

func readJSONMap(path, label string) (map[string]any, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("read %s %q: %w", label, path, err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, false, nil
	}
	root := map[string]any{}
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, false, fmt.Errorf("parse %s %q: %w", label, path, err)
	}
	return root, true, nil
}

func writeJSON(path string, root map[string]any) (bool, error) {
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return false, err
	}
	out = append(out, '\n')
	wr, err := filemerge.WriteFileAtomic(path, out, 0o644)
	if err != nil {
		return false, err
	}
	return wr.Changed, nil
}

func removePathIfExists(path string) (bool, error) {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if err := os.RemoveAll(path); err != nil {
		return false, err
	}
	return true, nil
}

func stringSlice(value any) []string {
	items, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}
