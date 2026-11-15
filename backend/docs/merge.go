package main

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

type source struct {
	Name string
	Doc  map[string]any
}

type mergeResult struct {
	Doc      map[string]any
	Prefixes map[string]string
	Warnings []string
}

var httpMethods = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}

// merge combines several OpenAPI 3.0 documents into one:
//   - paths are copied as-is, a path defined by two services is kept from the first one only
//   - identical components (e.g. shared models) are stored once. Components that
//     match by name but differ are renamed to "<Service>.<Name>"
//   - tags are prefixed with the service name so Swagger UI groups by service
func merge(info map[string]any, sources []source) mergeResult {
	out := map[string]any{
		"openapi":    "3.0.3",
		"info":       info,
		"paths":      map[string]any{},
		"components": map[string]any{},
	}
	res := mergeResult{Doc: out, Prefixes: map[string]string{}}

	outPaths := out["paths"].(map[string]any)
	outComponents := out["components"].(map[string]any)
	var outTags []any
	seenTags := map[string]bool{}
	operationIDs := map[string]bool{}

	addTag := func(tag map[string]any) {
		name, _ := tag["name"].(string)
		if !seenTags[name] {
			seenTags[name] = true
			outTags = append(outTags, tag)
		}
	}

	for _, src := range sources {
		components := asMap(src.Doc["components"])
		renames := componentRenames(src.Name, components, outComponents)

		for section, items := range components {
			outSection := asMap(outComponents[section])
			if outSection == nil {
				outSection = map[string]any{}
				outComponents[section] = outSection
			}
			for name, item := range asMap(items) {
				target := name
				if renamed, ok := renames[componentRef(section, name)]; ok {
					target = strings.TrimPrefix(renamed, "#/components/"+section+"/")
				} else if _, exists := outSection[name]; exists {
					continue // identical component already present
				}
				outSection[target] = rewriteRefs(item, renames)
			}
		}

		prefix := func(tag string) string { return src.Name + " / " + tag }
		for _, t := range asSlice(src.Doc["tags"]) {
			tag := copyMap(asMap(t))
			if name, ok := tag["name"].(string); ok {
				tag["name"] = prefix(name)
				addTag(tag)
			}
		}

		paths := asMap(src.Doc["paths"])
		for _, path := range slices.Sorted(maps.Keys(paths)) {
			rawItem := paths[path]
			if _, exists := outPaths[path]; exists {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s: path %s is already provided by another service, skipped", src.Name, path))
				continue
			}

			item := asMap(rewriteRefs(rawItem, renames))
			for _, method := range httpMethods {
				op := asMap(item[method])
				if op == nil {
					continue
				}

				var tags []any
				for _, t := range asSlice(op["tags"]) {
					if name, ok := t.(string); ok {
						tags = append(tags, prefix(name))
						addTag(map[string]any{"name": prefix(name)})
					}
				}
				if len(tags) == 0 {
					tags = []any{src.Name}
					addTag(map[string]any{"name": src.Name})
				}
				op["tags"] = tags

				if id, ok := op["operationId"].(string); ok {
					if operationIDs[id] {
						id = src.Name + id
						op["operationId"] = id
					}
					operationIDs[id] = true
				}
			}
			outPaths[path] = item

			seg := servicePrefix(path)
			if owner, taken := res.Prefixes[seg]; taken && owner != src.Name {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s: path prefix %s is already routed to %s; requests for %s will go there", src.Name, seg, owner, path))
				continue
			}
			res.Prefixes[seg] = src.Name
		}
	}

	if len(outTags) > 0 {
		out["tags"] = outTags
	}
	return res
}

func componentRenames(service string, components, merged map[string]any) map[string]string {
	renames := map[string]string{}
	for changed := true; changed; {
		changed = false
		for section, items := range components {
			existing := asMap(merged[section])
			for name, item := range asMap(items) {
				ref := componentRef(section, name)
				if _, done := renames[ref]; done {
					continue
				}
				current, ok := existing[name]
				if !ok || reflect.DeepEqual(rewriteRefs(item, renames), current) {
					continue
				}
				renames[ref] = componentRef(section, service+"."+name)
				changed = true
			}
		}
	}
	return renames
}

func componentRef(section, name string) string {
	return "#/components/" + section + "/" + name
}

func rewriteRefs(v any, renames map[string]string) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, child := range val {
			if ref, ok := child.(string); ok && k == "$ref" {
				if renamed, ok := renames[ref]; ok {
					ref = renamed
				}
				out[k] = ref
				continue
			}
			out[k] = rewriteRefs(child, renames)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, child := range val {
			out[i] = rewriteRefs(child, renames)
		}
		return out
	default:
		return v
	}
}

func servicePrefix(path string) string {
	first, rest, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	if first == "api" && rest != "" {
		second, _, _ := strings.Cut(rest, "/")
		return "/api/" + second
	}
	return "/" + first
}

func asMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func asSlice(v any) []any {
	s, _ := v.([]any)
	return s
}

func copyMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
