package agentkit

import "testing"

func TestKitPromptTemplateFileName(t *testing.T) {
	tests := []struct {
		out  string
		want string
	}{
		{"01-create-prd.md", "01-create-prd.template.md"},
		{"00-session-router.md", "00-session-router.template.md"},
		{"04-research-rules.md", "04-research-rules.template.md"},
	}
	for _, tt := range tests {
		if got := kitPromptTemplateFileName(tt.out); got != tt.want {
			t.Errorf("kitPromptTemplateFileName(%q) = %q, want %q", tt.out, got, tt.want)
		}
	}
}
