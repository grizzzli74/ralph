package kitembed

import (
	"embed"
	"io/fs"
)

//go:embed all:kit/prompts all:kit/cursor-rules-by-stack all:kit/config all:kit/optional all:kit/schemas kit/default-stack-profile.md
//go:embed kit/README.md kit/STACK_PROFILE.md kit/gitignore.snippet
var embeddedRoot embed.FS

// Embedded — корень набора шаблонов agent-prompt-kit (каталоги prompts/, cursor-rules-by-stack, config/ и т.д.).
var Embedded fs.FS

func init() {
	sub, err := fs.Sub(embeddedRoot, "kit")
	if err != nil {
		panic("kitembed: " + err.Error())
	}
	Embedded = sub
}
