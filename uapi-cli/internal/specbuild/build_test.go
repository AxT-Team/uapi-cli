package specbuild

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSchemaDigestPreservesPropertiesAndVariants(t *testing.T) {
	digest := schemaDigest(&openapi3.SchemaRef{
		Value: &openapi3.Schema{
			Type:        "object",
			Description: "Root response.",
			Required:    []string{"text"},
			Properties: openapi3.Schemas{
				"failure": {
					Value: &openapi3.Schema{
						OneOf: openapi3.SchemaRefs{
							{
								Value: &openapi3.Schema{
									Title: "Missing image source",
									Type:  "object",
									Properties: openapi3.Schemas{
										"code": {Value: &openapi3.Schema{Type: "string"}},
									},
								},
							},
						},
					},
				},
				"image": {
					Value: &openapi3.Schema{
						Type:    "object",
						Example: map[string]any{"width": 1280, "height": 720},
					},
				},
				"text": {
					Value: &openapi3.Schema{
						Type:        "string",
						Description: "Joined OCR text.",
					},
				},
			},
		},
	})

	if digest == nil {
		t.Fatal("expected digest")
	}
	if digest.Type != "object" {
		t.Fatalf("digest type = %q, want object", digest.Type)
	}
	if digest.Description != "Root response." {
		t.Fatalf("digest description = %q", digest.Description)
	}
	if len(digest.Properties) != 3 {
		t.Fatalf("property count = %d, want 3", len(digest.Properties))
	}
	if digest.Properties[0].Name != "failure" {
		t.Fatalf("first property = %q, want failure", digest.Properties[0].Name)
	}
	if digest.Properties[1].Name != "image" {
		t.Fatalf("second property = %q, want image", digest.Properties[1].Name)
	}
	if digest.Properties[2].Name != "text" {
		t.Fatalf("third property = %q, want text", digest.Properties[2].Name)
	}
	image := digest.Properties[1].Schema
	if image == nil || len(image.Properties) != 2 {
		t.Fatalf("image properties = %#v", image)
	}
	if image.Properties[0].Name != "height" || image.Properties[1].Name != "width" {
		t.Fatalf("image property names = %#v", image.Properties)
	}
	if !digest.Properties[2].Required {
		t.Fatal("text should be marked required")
	}
	if digest.Properties[2].Schema == nil || digest.Properties[2].Schema.Description != "Joined OCR text." {
		t.Fatalf("text description = %#v", digest.Properties[2].Schema)
	}
	failure := digest.Properties[0].Schema
	if failure == nil || len(failure.OneOf) != 1 {
		t.Fatalf("failure variants = %#v", failure)
	}
	if failure.OneOf[0].Title != "Missing image source" {
		t.Fatalf("variant title = %q", failure.OneOf[0].Title)
	}
	if len(failure.OneOf[0].Properties) != 1 || failure.OneOf[0].Properties[0].Name != "code" {
		t.Fatalf("variant properties = %#v", failure.OneOf[0].Properties)
	}
}

func TestBuildFromFileNormalizesOpenAPI31AndUIExtensions(t *testing.T) {
	spec := `{
  "openapi": "3.1.0",
  "info": {
    "title": "UApiPro REST API",
    "summary": "OpenAPI 3.1 summary field",
    "version": "1.0.0"
  },
  "paths": {
    "/ai/models": {
      "get": {
        "operationId": "get-ai-models",
        "summary": "List AI models",
        "tags": ["AI & Models"],
        "parameters": [
          {
            "name": "provider",
            "in": "query",
            "schema": {
              "type": "string",
              "enum": ["openai"],
              "enumLabels": {"openai": "OpenAI"}
            }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "description": "Non-standard media type description",
                "schema": {
                  "type": "object",
                  "properties": {
                    "qq_level": {
                      "type": ["integer", "null"]
                    }
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}`
	specPath := filepath.Join(t.TempDir(), "openapi.json")
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	idx, err := BuildFromFile(specPath)
	if err != nil {
		t.Fatalf("BuildFromFile returned error: %v", err)
	}
	if len(idx.Operations) != 1 {
		t.Fatalf("operation count = %d, want 1", len(idx.Operations))
	}
	op := idx.Operations[0]
	if op.OperationID != "get-ai-models" || op.Path != "/api/v1/ai/models" {
		t.Fatalf("unexpected operation: %+v", op)
	}
	if len(op.Responses) != 1 || op.Responses[0].Schema == nil || len(op.Responses[0].Schema.Properties) != 1 {
		t.Fatalf("unexpected response schema: %+v", op.Responses)
	}
	if got := op.Responses[0].Schema.Properties[0].Schema.Type; got != "integer" {
		t.Fatalf("nullable integer type = %q, want integer", got)
	}
}
