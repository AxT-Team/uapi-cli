package specindex

import (
	"slices"
	"testing"
)

func TestLoadEmbeddedContainsSyncedOperationsAndSchemaUpdates(t *testing.T) {
	idx, err := LoadEmbedded()
	if err != nil {
		t.Fatalf("LoadEmbedded returned error: %v", err)
	}
	if len(idx.Operations) != 115 {
		t.Fatalf("embedded operation count = %d, want 115", len(idx.Operations))
	}
	if len(idx.Tags) != 21 {
		t.Fatalf("embedded tag count = %d, want 21", len(idx.Tags))
	}

	requiredNewOps := []string{
		"get-ai-models",
		"get-daily-word",
		"get-dictionary-audio",
		"get-dictionary-lookup",
		"get-dictionary-suggest",
		"get-food-ingredient",
		"get-food-ingredient-detail",
		"get-food-recipe",
		"get-food-recipe-detail",
		"get-game-minecraft-bedrockstatus",
		"get-game-minecraft-mods",
		"get-game-minecraft-version",
		"get-game-steam-servers",
		"get-misc-movie-box-office",
		"get-misc-movie-rating-rank",
		"get-misc-weather-history",
		"get-saying-random",
		"post-execution-run",
		"post-image-matting",
		"post-watermark-decode",
		"post-watermark-embed",
		"post-watermark-label",
		"post-watermark-producer-code",
	}
	for _, opID := range requiredNewOps {
		if _, err := idx.ResolveOperation(opID); err != nil {
			t.Fatalf("expected operation %q to be indexed: %v", opID, err)
		}
	}

	sensitiveOp, err := idx.ResolveOperation("post-sensitive-word-analyze")
	if err != nil {
		t.Fatalf("resolve post-sensitive-word-analyze: %v", err)
	}
	if sensitiveOp.RequestBody == nil || sensitiveOp.RequestBody.FieldByName("keyword") == nil {
		t.Fatalf("post-sensitive-word-analyze should include keyword field")
	}

	hotboardOp, err := idx.ResolveOperation("get-misc-hotboard")
	if err != nil {
		t.Fatalf("resolve get-misc-hotboard: %v", err)
	}
	var hotboardEnum []string
	for _, p := range hotboardOp.Parameters {
		if p.Name == "type" && p.Schema != nil {
			hotboardEnum = p.Schema.Enum
		}
	}
	for _, expected := range []string{"fanqie-finish", "jjwxc-finish", "nodeseek-hot", "qidian-finish"} {
		if !slices.Contains(hotboardEnum, expected) {
			t.Fatalf("get-misc-hotboard type enum missing %q", expected)
		}
	}
	if slices.Contains(hotboardEnum, "hostloc") {
		t.Fatalf("get-misc-hotboard type enum should not contain deprecated hostloc")
	}

	for _, translateOpID := range []string{"post-translate-text", "post-ai-translate"} {
		op, err := idx.ResolveOperation(translateOpID)
		if err != nil {
			t.Fatalf("resolve %s: %v", translateOpID, err)
		}
		if len(op.Parameters) == 0 || op.Parameters[0].Schema == nil {
			t.Fatalf("%s missing language parameter schema", translateOpID)
		}
		enum := op.Parameters[0].Schema.Enum
		if !slices.Contains(enum, "no") {
			t.Fatalf("%s language enum missing \"no\"", translateOpID)
		}
		if slices.Contains(enum, "false") {
			t.Fatalf("%s language enum contains boolean-mangled \"false\"", translateOpID)
		}
	}
}
