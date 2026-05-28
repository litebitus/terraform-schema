// Copyright IBM Corp. 2020, 2026
// SPDX-License-Identifier: MPL-2.0

package schema

import (
	"github.com/hashicorp/go-version"
	"github.com/hashicorp/hcl-lang/schema"

	v1_11_test "github.com/hashicorp/terraform-schema/internal/schema/tests/1.11"
)

// TestSchema returns the static schema for a test
// configuration (*.tftest.hcl) file.
func TestSchema(v *version.Version) *schema.BodySchema {
	bs := v1_11_test.TestSchema(v)

	bs.Blocks["test"] = testBlockSchema()
	bs.Blocks["run"] = patchRunBlockSchema(bs.Blocks["run"])

	return bs
}
