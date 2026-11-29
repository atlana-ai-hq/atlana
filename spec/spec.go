// Package spec embeds the JSON Schemas of the Atlana format, so the CLI
// validates manifests against exactly the same file published in spec/.
package spec

import _ "embed"

// APIVersion is the current manifest version (ADR 0008).
const APIVersion = "atlana/v1"

// LegacyAPIVersion is still accepted, with a warning, for packs from before v1.
const LegacyAPIVersion = "atlana/v1alpha1"

// Supported says whether the CLI reads manifests with this apiVersion.
func Supported(v string) bool { return v == APIVersion || v == LegacyAPIVersion }

// PackSchema is the JSON Schema of atlana.yaml.
//
//go:embed schemas/atlana.schema.json
var PackSchema []byte
