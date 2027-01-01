// Package verificationrecipes embeds the versioned verification recipes so
// productive prompt composition is independent of working directory and uses
// checksum-verified data.
package verificationrecipes

import "embed"

// FS contains the checked-in recipe schema, manifest and recipes.
//
//go:embed schema.json manifest.json go-general/recipe.json p1/recipe.json p2/recipe.json p3/recipe.json p4/recipe.json p5/recipe.json
var FS embed.FS
