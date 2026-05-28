// Copyright IBM Corp. 2020, 2026
// SPDX-License-Identifier: MPL-2.0

package schema

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-version"
)

func TestCoreTestSchemaForVersion_tooOld(t *testing.T) {
	v := version.Must(version.NewVersion("1.5.0"))
	_, err := CoreTestSchemaForVersion(v)
	if err == nil {
		t.Fatal("expected error for v1.5")
	}
	if !strings.Contains(err.Error(), "no compatible schema") {
		t.Fatalf("error mismatch: %q", err.Error())
	}
}

func TestCoreTestSchemaForVersion_parallel_v1_12(t *testing.T) {
	v := version.Must(version.NewVersion("1.12.0"))
	bodySchema, err := CoreTestSchemaForVersion(v)
	if err != nil {
		t.Fatal(err)
	}

	testBlock, ok := bodySchema.Blocks["test"]
	if !ok {
		t.Fatal("expected test block in schema for v1.12")
	}
	if _, ok := testBlock.Body.Attributes["parallel"]; !ok {
		t.Fatal("expected parallel attribute on test block for v1.12")
	}

	runBlock, ok := bodySchema.Blocks["run"]
	if !ok {
		t.Fatal("expected run block in schema")
	}
	if _, ok := runBlock.Body.Attributes["parallel"]; !ok {
		t.Fatal("expected parallel attribute on run block for v1.12")
	}

	if err := bodySchema.Validate(); err != nil {
		t.Fatalf("schema validation failed: %s", err)
	}
}

func TestCoreTestSchemaForVersion_no_parallel_v1_11(t *testing.T) {
	v := version.Must(version.NewVersion("1.11.0"))
	bodySchema, err := CoreTestSchemaForVersion(v)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := bodySchema.Blocks["test"]; ok {
		t.Fatal("did not expect test block in schema for v1.11")
	}

	runBlock := bodySchema.Blocks["run"]
	if _, ok := runBlock.Body.Attributes["parallel"]; ok {
		t.Fatal("did not expect parallel attribute on run block for v1.11")
	}
}
