package manifest

import (
	"path/filepath"
	"strings"
)

// OllamaModelName returns the name `ollama list` shows for the model whose manifest is
// at manifests/<registry>/<namespace>/<model>/<tag>: "model:tag" for Ollama's library,
// "namespace/model:tag" for other namespaces on Ollama's registry, and
// "registry/namespace/model:tag" for other registries (e.g. hf.co/user/repo:Q8_0).
func OllamaModelName(manifestPath string) string {
	tag := filepath.Base(manifestPath)
	modelDir := filepath.Dir(manifestPath)
	namespaceDir := filepath.Dir(modelDir)
	registry := filepath.Base(filepath.Dir(namespaceDir))
	namespace := filepath.Base(namespaceDir)
	model := filepath.Base(modelDir)

	var name string
	switch {
	case !isDefaultRegistry(registry):
		name = registry + "/" + namespace + "/" + model
	case namespace != libraryNamespace:
		name = namespace + "/" + model
	default:
		name = model
	}
	return name + ":" + tag
}

// ExcludeSet holds models that must not be linked, named as `ollama list` shows them.
// Matching ignores case, and a name without a tag means ":latest", as in Ollama.
type ExcludeSet map[string]bool

// NewExcludeSet builds an ExcludeSet; blank entries are ignored.
func NewExcludeSet(names []string) ExcludeSet {
	set := ExcludeSet{}
	for _, name := range names {
		if key := normalizeModelName(name); key != "" {
			set[key] = true
		}
	}
	return set
}

// Matches reports whether the model whose manifest is at manifestPath is excluded.
func (s ExcludeSet) Matches(manifestPath string) bool {
	return len(s) > 0 && s[normalizeModelName(OllamaModelName(manifestPath))]
}

func normalizeModelName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return ""
	}
	if !strings.Contains(name[strings.LastIndex(name, "/")+1:], ":") {
		name += ":latest"
	}
	return name
}
