package cli

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// TestExampleFixForCLIUsageCode covers the example/fix hints attached to CLI
// usage error codes by explain.go.
func TestExampleFixForCLIUsageCode(t *testing.T) {
	cases := []struct {
		code string
		want []string
	}{
		{
			code: "CONFIG_EXISTS",
			want: []string{"Rerun with --overwrite if replacing the local config is intended.", "agr config path"},
		},
		{
			code: "JQ_REQUIRES_JSON",
			want: []string{"Add -o json, for example: agr status -o json --jq '.Data'."},
		},
		{
			code: "MISSING_CODE",
			want: []string{"Provide code with -c/--code, -f/--file, or stdin."},
		},
		{
			code: "INVALID_REQUEST_INPUT",
			want: []string{"Review the command schema or request skeleton and retry with a matching JSON shape.", "agr schema -o json"},
		},
		{
			code: "SOME_UNKNOWN_CODE",
			want: []string{"agr schema -o json", "Review the command help and retry with valid flags or arguments."},
		},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			got := fixForCLIUsageCode(tc.code)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("fixForCLIUsageCode(%q) = %q, want %q", tc.code, got, tc.want)
			}
		})
	}

	// Every CLI usage code dispatched through fixForCLIUsageCode must yield
	// at least one non-empty remediation step.
	codes := []string{
		"INVALID_USAGE", "JQ_REQUIRES_JSON", "SKELETON_UNSUPPORTED", "CONFLICTING_FLAGS",
		"CONFLICTING_INPUTS", "MISSING_CODE", "INVALID_ENV", "INVALID_PORT", "INVALID_PAGINATION",
		"INVALID_LOCAL_PATH", "INVALID_ADDRESS", "INVALID_SHELL", "INVALID_CLEANUP",
		"MISSING_SEPARATOR", "STDOUT_CONFLICT", "ADB_NOT_FOUND", "UNSUPPORTED_LANGUAGE",
		"MISSING_ACTION", "NDJSON_REQUIRES_STREAM", "STREAM_JSON_CONFLICT", "TTY_REQUIRED",
		"UNIMPLEMENTED_COMMAND", "CONFIG_EXISTS", "CONFIG_INIT_FAILED", "DOCTOR_CHECKS_FAILED",
		"PARTIAL_DELETE_FAILED", "TOOL_NOT_FOUND", "INVALID_REQUEST_INPUT",
	}
	for _, code := range codes {
		fix := fixForCLIUsageCode(code)
		if len(fix) == 0 {
			t.Errorf("fixForCLIUsageCode(%q) returned no steps", code)
			continue
		}
		for _, step := range fix {
			if strings.TrimSpace(step) == "" {
				t.Errorf("fixForCLIUsageCode(%q) returned an empty step", code)
			}
		}
	}
}

// TestExampleRenderSchemaText covers the human-readable schema rendering,
// including optional sections and flag examples.
func TestExampleRenderSchemaText(t *testing.T) {
	t.Run("minimal schema omits optional sections", func(t *testing.T) {
		var buf bytes.Buffer
		renderSchemaText(&buf, CommandSchema{Name: "agr", Summary: "root command", Idempotency: "N/A"})
		got := buf.String()
		for _, want := range []string{
			"Command:         agr\n",
			"Summary:         root command\n",
			"Mutation:        false\n",
			"CreatesResource: false\n",
			"Idempotency:     N/A\n",
			"SupportsJson:    false\n",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("renderSchemaText output missing %q:\n%s", want, got)
			}
		}
		for _, unwanted := range []string{"Aliases:", "Kind:", "ResolvedFrom:", "Subcommands:", "Args:", "Flags:"} {
			if strings.Contains(got, unwanted) {
				t.Errorf("renderSchemaText output unexpectedly contains %q:\n%s", unwanted, got)
			}
		}
	})

	t.Run("full schema renders sections and flag examples", func(t *testing.T) {
		schema := CommandSchema{
			Name:            "instance.create",
			Summary:         "Create a sandbox instance",
			Aliases:         []string{"inst.create", "new"},
			Kind:            "generated",
			ResolvedFrom:    "api.CreateInstance",
			Mutation:        true,
			CreatesResource: true,
			Idempotency:     "client-token",
			SupportsJson:    true,
			Subcommands:     []string{"help"},
			Args: []ArgSchema{
				{Name: "name", Type: "string", Required: true},
				{Name: "files", Type: "[]string", Variadic: true},
			},
			Flags: []FlagSchema{
				{
					Name:        "output",
					Shorthand:   "o",
					Type:        "string",
					Description: "Output format",
					Format:      "json|table",
					Default:     "json",
					Examples:    []string{"-o json", "-o table"},
				},
				{Name: "dry-run", Type: "bool"},
			},
		}
		var buf bytes.Buffer
		renderSchemaText(&buf, schema)
		got := buf.String()
		wantLines := []string{
			"Command:         instance.create",
			"Summary:         Create a sandbox instance",
			"Aliases:         inst.create, new",
			"Kind:            generated",
			"ResolvedFrom:    api.CreateInstance",
			"Mutation:        true",
			"CreatesResource: true",
			"SupportsJson:    true",
			"Subcommands:",
			"  help",
			"Args:",
			"string (required)",
			"[]string",
			"Flags:",
			"  --output (-o)  string",
			"      Output format",
			"      Format: json|table",
			"      Default: json",
			"      Example: -o json",
			"      Example: -o table",
			"  --dry-run  bool",
		}
		for _, line := range wantLines {
			if !strings.Contains(got, line+"\n") {
				t.Errorf("renderSchemaText output missing line %q:\n%s", line, got)
			}
		}
	})
}

// TestExampleMergeFlagSchemas covers overlay merging of flag schemas.
func TestExampleMergeFlagSchemas(t *testing.T) {
	t.Run("appends new flags in override order", func(t *testing.T) {
		base := []FlagSchema{
			{Name: "output", Type: "string"},
			{Name: "help", Type: "bool"},
		}
		overrides := []FlagSchema{
			{Name: "limit", Type: "int"},
			{Name: "offset", Type: "int"},
		}
		want := []FlagSchema{
			{Name: "output", Type: "string"},
			{Name: "help", Type: "bool"},
			{Name: "limit", Type: "int"},
			{Name: "offset", Type: "int"},
		}
		got := mergeFlagSchemas(base, overrides)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("mergeFlagSchemas() = %#v, want %#v", got, want)
		}
		// The returned slice must not alias the base slice.
		got[0].Description = "changed"
		if base[0].Description != "" {
			t.Fatal("mergeFlagSchemas returned a slice aliasing base")
		}
	})

	t.Run("overrides existing flags in place", func(t *testing.T) {
		base := []FlagSchema{
			{
				Name:             "output",
				Type:             "string",
				Description:      "old description",
				Default:          "table",
				Examples:         []string{"old example"},
				Values:           []string{"json", "table"},
				IncompatibleWith: []string{"ndjson"},
				AllowsOutput:     []string{"json"},
			},
			{Name: "help", Type: "bool"},
		}
		overrides := []FlagSchema{
			{Name: "help", Shorthand: "h"},
			{Name: "output", Shorthand: "o", Description: "new description", Examples: []string{"-o json"}},
		}
		want := []FlagSchema{
			{
				Name:             "output",
				Type:             "string",
				Shorthand:        "o",
				Description:      "new description",
				Default:          "table",
				Examples:         []string{"-o json"},
				Values:           []string{"json", "table"},
				IncompatibleWith: []string{"ndjson"},
				AllowsOutput:     []string{"json"},
			},
			{Name: "help", Type: "bool", Shorthand: "h"},
		}
		got := mergeFlagSchemas(base, overrides)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("mergeFlagSchemas() = %#v, want %#v", got, want)
		}
		if !reflect.DeepEqual(base[0].Examples, []string{"old example"}) || base[0].Description != "old description" {
			t.Fatal("mergeFlagSchemas mutated the base slice")
		}
	})

	t.Run("nil inputs", func(t *testing.T) {
		if got := mergeFlagSchemas(nil, nil); len(got) != 0 {
			t.Fatalf("mergeFlagSchemas(nil, nil) = %#v, want empty", got)
		}
		overrides := []FlagSchema{{Name: "limit", Type: "int"}}
		if got := mergeFlagSchemas(nil, overrides); !reflect.DeepEqual(got, overrides) {
			t.Fatalf("mergeFlagSchemas(nil, overrides) = %#v, want %#v", got, overrides)
		}
	})
}
