package tools

import (
	"testing"

	"github.com/lucasnevespereira/nevinho/llm"
)

func TestCompactToolDefsPreservesNamesAndSchemas(t *testing.T) {
	input := []llm.ToolDef{
		{
			Name:        "bash",
			Description: "Original long description",
			Schema:      `{"type":"object","properties":{"command":{"type":"string"}}}`,
		},
		{
			Name:        "custom",
			Description: "Custom description",
			Schema:      `{"type":"object"}`,
		},
	}

	got := CompactToolDefs(input)

	if len(got) != len(input) {
		t.Fatalf("got %d tools, want %d", len(got), len(input))
	}

	for i := range input {
		if got[i].Name != input[i].Name {
			t.Errorf("tool %d name changed", i)
		}
		if got[i].Schema != input[i].Schema {
			t.Errorf("tool %s schema changed", input[i].Name)
		}
	}

	if got[0].Description == input[0].Description {
		t.Fatal("bash description was not compacted")
	}
	if got[1].Description != input[1].Description {
		t.Fatal("unknown tool description should remain unchanged")
	}
	if input[0].Description != "Original long description" {
		t.Fatal("original definitions were modified")
	}
}
