// Copyright IBM Corp. 2020, 2026
// SPDX-License-Identifier: MPL-2.0

package schema

import (
	"github.com/hashicorp/hcl-lang/schema"
)

func patchRunBlockSchema(bs *schema.BlockSchema) *schema.BlockSchema {
	bs.Body.Attributes["parallel"] = runParallelAttributeSchema()
	return bs
}
