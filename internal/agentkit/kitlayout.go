package agentkit

import (
	"path"
	"strings"
)

// Пути относительно корня kit (встроенного FS или каталога из флага -kit).
const (
	kitDirPrompts            = "prompts"
	kitDirCursorRulesByStack = "cursor-rules-by-stack"
	kitFileWorkspaceTemplate = "_workspace.template.mdc"
)

func kitPathPrompt(name string) string {
	return path.Join(kitDirPrompts, name)
}

// kitPromptTemplateFileName — имя файла шаблона в kit для готового имени в generated-prompts/
// (например 01-create-prd.md → 01-create-prd.template.md).
func kitPromptTemplateFileName(outputFileName string) string {
	ext := path.Ext(outputFileName)
	if ext == "" {
		return outputFileName + ".template"
	}
	base := strings.TrimSuffix(outputFileName, ext)
	return base + ".template" + ext
}

func kitPathStackRule(stackID string) string {
	return path.Join(kitDirCursorRulesByStack, stackID+".mdc")
}

func kitPathWorkspaceTemplate() string {
	return path.Join(kitDirCursorRulesByStack, kitFileWorkspaceTemplate)
}
