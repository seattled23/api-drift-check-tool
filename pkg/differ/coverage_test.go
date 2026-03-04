package differ

import (
	"testing"

	"api-drift-check/internal/models"
	"api-drift-check/pkg/loader"
	"os"
	"path/filepath"
)

func TestCompare_Coverage(t *testing.T) {
	tests := []struct {
		name        string
		oldSpec     string
		newSpec     string
		expectLevel models.ChangeType
		expectMsg   string
	}{
		{
			name: "nested field type change",
			oldSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      responses:
        '200':
          content:
            application/json:
              schema:
                type: object
                properties:
                  user:
                    type: object
                    properties:
                      id:
                        type: integer
`,
			newSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      responses:
        '200':
          content:
            application/json:
              schema:
                type: object
                properties:
                  user:
                    type: object
                    properties:
                      id:
                        type: string
`,
			expectLevel: models.Breaking,
			expectMsg:   "type changed at 'user.id'",
		},
		{
			name: "array item type change",
			oldSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      responses:
        '200':
          content:
            application/json:
              schema:
                type: array
                items:
                  type: integer
`,
			newSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      responses:
        '200':
          content:
            application/json:
              schema:
                type: array
                items:
                  type: string
`,
			expectLevel: models.Breaking,
			expectMsg:   "type changed at '[]'",
		},
		{
			name: "new optional parameter",
			oldSpec: `openapi: 3.0.0
paths:
  /a:
    get: {}`,
			newSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      parameters:
        - name: q
          in: query
          required: false
          schema: { type: string }`,
			expectLevel: models.Safe,
			expectMsg:   "New optional parameter added",
		},
		{
			name: "parameter became required",
			oldSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      parameters:
        - name: q
          in: query
          required: false
          schema: { type: string }`,
			newSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      parameters:
        - name: q
          in: query
          required: true
          schema: { type: string }`,
			expectLevel: models.Breaking,
			expectMsg:   "Parameter became required",
		},
		{
			name: "parameter became optional",
			oldSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      parameters:
        - name: q
          in: query
          required: true
          schema: { type: string }`,
			newSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      parameters:
        - name: q
          in: query
          required: false
          schema: { type: string }`,
			expectLevel: models.Safe,
			expectMsg:   "Parameter is no longer required",
		},
		{
			name: "new operation on existing path",
			oldSpec: `openapi: 3.0.0
paths:
  /a:
    get: {}`,
			newSpec: `openapi: 3.0.0
paths:
  /a:
    get: {}
    post: {}`,
			expectLevel: models.Safe,
			expectMsg:   "New operation POST /a added",
		},
		{
			name: "response removed",
			oldSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      responses:
        '200': { description: ok }
        '404': { description: not found }`,
			newSpec: `openapi: 3.0.0
paths:
  /a:
    get:
      responses:
        '200': { description: ok }`,
			expectLevel: models.Safe, // Logic says "continue", so no breaking change reported
			expectMsg:   "NO_CHANGES",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			td := t.TempDir()
			oldP := filepath.Join(td, "old.yaml")
			newP := filepath.Join(td, "new.yaml")
			_ = os.WriteFile(oldP, []byte(tc.oldSpec), 0644)
			_ = os.WriteFile(newP, []byte(tc.newSpec), 0644)

			o, _ := loader.LoadSpec(oldP)
			n, _ := loader.LoadSpec(newP)

			report := Compare(o, n)

			if tc.expectMsg == "NO_CHANGES" {
				if len(report.Changes) != 0 {
					t.Errorf("expected no changes; got %v", report.Changes)
				}
				return
			}

			found := false
			for _, c := range report.Changes {
				if c.Level == tc.expectLevel { // Matches level
					// Check message if needed
					if tc.expectMsg == "" || contains(c.Message, tc.expectMsg) {
						found = true
						break
					}
				}
			}
			if !found {
				t.Errorf("expected change level %v with msg %q; got %+v", tc.expectLevel, tc.expectMsg, report.Changes)
			}
		})
	}
}

func TestCompare_NilSpecs(t *testing.T) {
	r := Compare(nil, nil)
	if r == nil || len(r.Changes) != 0 {
		t.Error("expected empty report for nil specs")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[0:len(substr)] == substr || (len(s) > len(substr) && contains(s[1:], substr))
}
