package manifest

import (
	"path/filepath"
	"testing"
)

func manifestAt(parts ...string) string {
	return filepath.Join(append([]string{"/home/u/.ollama/models", "manifests"}, parts...)...)
}

func TestOllamaModelNameMatchesOllamaList(t *testing.T) {
	cases := map[string]string{
		manifestAt("registry.ollama.ai", "library", "gemma4", "26b-a4b-it-q8_0"): "gemma4:26b-a4b-it-q8_0",
		manifestAt("ollama.com", "library", "gemma4", "e4b"):                     "gemma4:e4b",
		manifestAt("registry.ollama.ai", "srizon", "pixie", "latest"):             "srizon/pixie:latest",
		manifestAt("hf.co", "lordx64", "Qwable-v1-GGUF", "Q8_0"):                  "hf.co/lordx64/Qwable-v1-GGUF:Q8_0",
	}
	for path, want := range cases {
		if got := OllamaModelName(path); got != want {
			t.Errorf("OllamaModelName(%s) = %q, want %q", path, got, want)
		}
	}
}

func TestExcludeSetMatchesNamesAsOllamaListShowsThem(t *testing.T) {
	excluded := NewExcludeSet([]string{" gemma4:26b-a4b-it-q8_0 ", "hf.co/lordx64/qwable-v1-gguf:q8_0", "medgemma1.5", ""})
	excludedPaths := []string{
		manifestAt("ollama.com", "library", "gemma4", "26b-a4b-it-q8_0"),
		manifestAt("hf.co", "lordx64", "Qwable-v1-GGUF", "Q8_0"),         // case-insensitive
		manifestAt("registry.ollama.ai", "library", "medgemma1.5", "latest"), // no tag means :latest
	}
	for _, path := range excludedPaths {
		if !excluded.Matches(path) {
			t.Errorf("%s should be excluded", path)
		}
	}
	keptPaths := []string{
		manifestAt("ollama.com", "library", "gemma4", "26b-a4b-it-q4_K_M"),
		manifestAt("registry.ollama.ai", "library", "medgemma1.5", "4b-it-q8_0"),
	}
	for _, path := range keptPaths {
		if excluded.Matches(path) {
			t.Errorf("%s should not be excluded", path)
		}
	}
}

func TestEmptyExcludeSetMatchesNothing(t *testing.T) {
	if NewExcludeSet(nil).Matches(manifestAt("ollama.com", "library", "gemma4", "e4b")) {
		t.Fatal("empty set excluded a model")
	}
}
