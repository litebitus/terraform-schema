// Copyright IBM Corp. 2020, 2026
// SPDX-License-Identifier: MPL-2.0

package schema

import (
	"github.com/hashicorp/hcl-lang/lang"
	"github.com/hashicorp/hcl-lang/schema"
	"github.com/zclconf/go-cty/cty"
)

func testBlockSchema() *schema.BlockSchema {
	return &schema.BlockSchema{
		Description: lang.PlainText("Optional file-level configuration for a test file."),
		Body: &schema.BodySchema{
			Attributes: map[string]*schema.AttributeSchema{
				"parallel": testParallelAttributeSchema(),
			},
		},
	}
}

func testParallelAttributeSchema() *schema.AttributeSchema {
	return &schema.AttributeSchema{
		Constraint:  schema.LiteralType{Type: cty.Bool},
		IsOptional:  true,
		Description: lang.Markdown("If `true`, Terraform executes all eligible `run` blocks in parallel. Individual `run` blocks can override this setting. Defaults to `false`. Read more on [parallel execution](https://developer.hashicorp.com/terraform/language/tests#parallel-execution)."),
	}
}

func runParallelAttributeSchema() *schema.AttributeSchema {
	return &schema.AttributeSchema{
		Constraint:  schema.LiteralType{Type: cty.Bool},
		IsOptional:  true,
		Description: lang.Markdown("If `true`, Terraform attempts to execute this `run` block in parallel with other `run` blocks that also have `parallel` set to `true`, do not share state, and do not reference each other's outputs. Defaults to `false`. Read more on [parallel execution](https://developer.hashicorp.com/terraform/language/tests#parallel-execution)."),
	}
}
