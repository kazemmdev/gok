// Package skeleton holds the files `gok new` writes for a new service.
// Files ending in .tmpl are rendered with [[ ]] delimiters.
package skeleton

import "embed"

// FS holds the skeleton under files/ and the optional Docker files under docker/.
//
//go:embed all:files all:docker
var FS embed.FS
