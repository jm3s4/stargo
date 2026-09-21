package i18n

import "embed"

//go:embed messages/*.toml
var defaultMessagesFS embed.FS
