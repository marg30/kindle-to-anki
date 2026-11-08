package dictionary

import (
	"context"
	"strings"
	"testing"
)

func TestDWDSDictionary_Lookup(t *testing.T) {
	ctx := context.Background()
	dict := DwdsDictionary{}

	definition, err := dict.Lookup(ctx, "Haus")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if definition == nil {
		t.Error("Expected definition, got nil")
	}

	// Check word includes Haus
	if strings.Contains(definition.Word, "Haus") == false {
		t.Errorf("Expected word 'Haus', got '%s'", definition.Word)
	}

	if definition.Meaning == "" {
		t.Error("Expected non-empty meaning, got empty string")
	}

	if definition.PartOfSpeech == "" {
		t.Error("Expected non-empty part of speech, got empty string")
	}
}
