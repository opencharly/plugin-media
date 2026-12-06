package media

import (
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/opencharly/plugin-media/candy/plugin-media/params"
)

// TestParamsYamlTagsMatchTheJsonKeys proves the projection's yaml tags track the wire
// keys: the authored snake_case key must populate the field its json tag names. Without
// the schemaretag pass the field answers only its lowercased Go name, so this test fails.
func TestParamsYamlTagsMatchTheJsonKeys(t *testing.T) {
	var in params.TranscodeInput
	if err := yaml.Unmarshal([]byte("source_artifact: clip.mp4\nartifact_min_bytes: 1024\n"), &in); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	if in.SourceArtifact != "clip.mp4" || in.ArtifactMinBytes != 1024 {
		t.Fatalf("yaml tags do not track the json keys: got %+v", in)
	}
}
