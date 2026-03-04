package differ

import (
	"fmt"
	"strings"

	"api-drift-check/internal/models"

	"github.com/getkin/kin-openapi/openapi3"
)

// Compare performs a static comparison between two OpenAPI specs and
// returns a DiffReport describing breaking and safe changes according to
// the project's Business Logic rules.
func Compare(oldSpec, newSpec *openapi3.T) *models.DiffReport {
	report := &models.DiffReport{}

	oldPaths := map[string]*openapi3.PathItem{}
	newPaths := map[string]*openapi3.PathItem{}

	if oldSpec != nil && oldSpec.Paths != nil {
		for p, pi := range oldSpec.Paths {
			oldPaths[p] = pi
		}
	}
	if newSpec != nil && newSpec.Paths != nil {
		for p, pi := range newSpec.Paths {
			newPaths[p] = pi
		}
	}

	// Detect endpoint removals and per-operation removals / comparisons
	for path, oldPI := range oldPaths {
		newPI, ok := newPaths[path]
		if !ok {
			// Entire path removed -> mark each old operation as Breaking
			for method, op := range operationsOf(oldPI) {
				id := fmt.Sprintf("endpoint:%s:%s:removed", path, method)
				report.Changes = append(report.Changes, models.Change{
					ID:      id,
					Path:    path,
					Level:   models.Breaking,
					Message: fmt.Sprintf("%s %s removed", method, path),
				})
				_ = op
			}
			continue
		}

		// Path exists in both -> compare operations
		oldOps := operationsOf(oldPI)
		newOps := operationsOf(newPI)

		for method, oldOp := range oldOps {
			newOp, ok := newOps[method]
			if !ok {
				id := fmt.Sprintf("endpoint:%s:%s:removed", path, method)
				report.Changes = append(report.Changes, models.Change{
					ID:      id,
					Path:    path,
					Level:   models.Breaking,
					Message: fmt.Sprintf("Operation %s %s removed", method, path),
				})
				continue
			}

			// Compare parameters
			compareParameters(path, method, oldOp, newOp, report)

			// Compare responses
			compareResponses(path, method, oldOp, newOp, report)
		}

		// New operations on existing path
		for method := range newOps {
			if _, ok := oldOps[method]; !ok {
				id := fmt.Sprintf("endpoint:%s:%s:new", path, method)
				report.Changes = append(report.Changes, models.Change{
					ID:      id,
					Path:    path,
					Level:   models.Safe,
					Message: fmt.Sprintf("New operation %s %s added", method, path),
				})
			}
		}
	}

	// Paths that are entirely new
	for path, newPI := range newPaths {
		if _, ok := oldPaths[path]; !ok {
			for method := range operationsOf(newPI) {
				id := fmt.Sprintf("endpoint:%s:%s:new", path, method)
				report.Changes = append(report.Changes, models.Change{
					ID:      id,
					Path:    path,
					Level:   models.Safe,
					Message: fmt.Sprintf("New operation %s %s added", method, path),
				})
			}
		}
	}

	// Summary
	report.Summary = fmt.Sprintf("Found %d changes", len(report.Changes))
	return report
}

// operationsOf returns a map of method->*Operation for a PathItem.
func operationsOf(pi *openapi3.PathItem) map[string]*openapi3.Operation {
	m := map[string]*openapi3.Operation{}
	if pi == nil {
		return m
	}
	if pi.Connect != nil {
		m["CONNECT"] = pi.Connect
	}
	if pi.Delete != nil {
		m["DELETE"] = pi.Delete
	}
	if pi.Get != nil {
		m["GET"] = pi.Get
	}
	if pi.Head != nil {
		m["HEAD"] = pi.Head
	}
	if pi.Options != nil {
		m["OPTIONS"] = pi.Options
	}
	if pi.Patch != nil {
		m["PATCH"] = pi.Patch
	}
	if pi.Post != nil {
		m["POST"] = pi.Post
	}
	if pi.Put != nil {
		m["PUT"] = pi.Put
	}
	if pi.Trace != nil {
		m["TRACE"] = pi.Trace
	}
	return m
}

// compareParameters implements Parameter Tightening, Relaxation, and Expansion rules.
func compareParameters(path, method string, oldOp, newOp *openapi3.Operation, report *models.DiffReport) {
	oldMap := map[string]*openapi3.Parameter{}
	newMap := map[string]*openapi3.Parameter{}

	for _, pref := range oldOp.Parameters {
		if pref == nil || pref.Value == nil {
			continue
		}
		key := paramKey(pref.Value)
		oldMap[key] = pref.Value
	}
	for _, pref := range newOp.Parameters {
		if pref == nil || pref.Value == nil {
			continue
		}
		key := paramKey(pref.Value)
		newMap[key] = pref.Value
	}

	// New parameters
	for key, np := range newMap {
		if _, ok := oldMap[key]; !ok {
			// New parameter added
			id := fmt.Sprintf("param:%s:%s:%s", path, method, key)
			if np.Required {
				// Parameter Tightening -> Breaking
				report.Changes = append(report.Changes, models.Change{
					ID:      id,
					Path:    path,
					Level:   models.Breaking,
					Message: fmt.Sprintf("New required parameter added: %s (in %s)", np.Name, np.In),
				})
			} else {
				// Expansion -> Safe
				report.Changes = append(report.Changes, models.Change{
					ID:      id,
					Path:    path,
					Level:   models.Safe,
					Message: fmt.Sprintf("New optional parameter added: %s (in %s)", np.Name, np.In),
				})
			}
		}
	}

	// Parameters present in both: check required toggles
	for key, op := range oldMap {
		if np, ok := newMap[key]; ok {
			if !op.Required && np.Required {
				// Tightening
				id := fmt.Sprintf("param:%s:%s:%s:required_added", path, method, key)
				report.Changes = append(report.Changes, models.Change{
					ID:      id,
					Path:    path,
					Level:   models.Breaking,
					Message: fmt.Sprintf("Parameter became required: %s (in %s)", np.Name, np.In),
				})
			} else if op.Required && !np.Required {
				// Relaxation
				id := fmt.Sprintf("param:%s:%s:%s:relaxed", path, method, key)
				report.Changes = append(report.Changes, models.Change{
					ID:      id,
					Path:    path,
					Level:   models.Safe,
					Message: fmt.Sprintf("Parameter is no longer required: %s (in %s)", np.Name, np.In),
				})
			}
		}
	}
}

func paramKey(p *openapi3.Parameter) string {
	return strings.ToLower(fmt.Sprintf("%s|%s", p.Name, p.In))
}

// compareResponses inspects response schemas for Type Change and Field Removal.
func compareResponses(path, method string, oldOp, newOp *openapi3.Operation, report *models.DiffReport) {
	if oldOp.Responses == nil || newOp.Responses == nil {
		return
	}

	for code, oldRef := range oldOp.Responses {
		newRef, ok := newOp.Responses[code]
		if !ok {
			// Response entirely removed -- not covered explicitly in rules; skip.
			continue
		}

		// Compare content schemas for common media types, prefer application/json
		oldContent := oldRef.Value.Content
		newContent := newRef.Value.Content
		if oldContent == nil || newContent == nil {
			continue
		}

		// Try to compare application/json then fallback to any common type
		media := "application/json"
		if oldContent[media] == nil || newContent[media] == nil {
			// look for any common media type
			media = ""
			for k := range oldContent {
				if _, ok := newContent[k]; ok {
					media = k
					break
				}
			}
			if media == "" {
				continue
			}
		}

		oldSchemaRef := oldContent[media].Schema
		newSchemaRef := newContent[media].Schema
		compareSchemaRecursive(path, method, code, "", oldSchemaRef, newSchemaRef, report)
	}
}

// compareSchemaRecursive compares two schema refs and records Field Removal and Type Change.
// parent is the property path (dot-separated) for nested fields.
func compareSchemaRecursive(path, method, code, parent string, oldRef, newRef *openapi3.SchemaRef, report *models.DiffReport) {
	if oldRef == nil || oldRef.Value == nil || newRef == nil || newRef.Value == nil {
		return
	}

	old := oldRef.Value
	new := newRef.Value

	// If types differ at this node -> Type Change
	if old.Type != "" && new.Type != "" && old.Type != new.Type {
		id := fmt.Sprintf("resp:%s:%s:%s:type_change:%s", path, method, code, parent)
		report.Changes = append(report.Changes, models.Change{
			ID:      id,
			Path:    path,
			Level:   models.Breaking,
			Message: fmt.Sprintf("Response %s %s %s: type changed at '%s' from '%s' to '%s'", method, path, code, parent, old.Type, new.Type),
		})
		// Continue to detect removals as well
	}

	// If both are objects, compare properties
	if old.Type == "object" || new.Type == "object" {
		oldProps := map[string]*openapi3.SchemaRef{}
		newProps := map[string]*openapi3.SchemaRef{}
		if old.Properties != nil {
			for k, v := range old.Properties {
				oldProps[k] = v
			}
		}
		if new.Properties != nil {
			for k, v := range new.Properties {
				newProps[k] = v
			}
		}

		// Field removals
		for prop := range oldProps {
			if _, ok := newProps[prop]; !ok {
				propPath := joinParent(parent, prop)
				id := fmt.Sprintf("resp:%s:%s:%s:field_removed:%s", path, method, code, propPath)
				report.Changes = append(report.Changes, models.Change{
					ID:      id,
					Path:    path,
					Level:   models.Breaking,
					Message: fmt.Sprintf("Response %s %s %s: field removed '%s'", method, path, code, propPath),
				})
			}
		}

		// For common props, recurse
		for prop, oldPropRef := range oldProps {
			if newPropRef, ok := newProps[prop]; ok {
				propPath := joinParent(parent, prop)
				compareSchemaRecursive(path, method, code, propPath, oldPropRef, newPropRef, report)
			}
		}
		return
	}

	// If both are arrays, compare item types
	if old.Type == "array" || new.Type == "array" {
		if old.Items != nil && new.Items != nil && old.Items.Value != nil && new.Items.Value != nil {
			compareSchemaRecursive(path, method, code, parent+"[]", old.Items, new.Items, report)
		}
		return
	}
}

func joinParent(parent, prop string) string {
	if parent == "" {
		return prop
	}
	return parent + "." + prop
}
