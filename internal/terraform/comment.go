package terraform

import (
	"fmt"
	"strings"

	"github.com/trygrit/gha-terraform-commentor/internal/templates"
)

func Comment(command Command, input, exitCode, workspace, detailsState string) (string, error) {
	const (
		maxCommentLength = 65536 // Max length for GitHub comments
	)

	tmpl, err := templates.LoadTemplates()
	if err != nil {
		return "", err
	}

	// Determine which template to use
	var tmplName string

	switch command {
	case CommandPlan:
		if exitCode == "0" || exitCode == "2" {
			// Process successful plan output
			input = ParsePlan(input, maxCommentLength)
			tmplName = "plan_success.tmpl"
		} else {
			tmplName = "plan_failure.tmpl"
		}
	case CommandApply:
		if exitCode == "0" {
			// For apply, we want to show the full output but clean it up
			input = strings.TrimSpace(input)
			tmplName = "apply_success.tmpl"
		} else {
			tmplName = "apply_failure.tmpl"
		}
	default:
		tmplName = "general.tmpl"
	}

	if tmpl.Lookup(tmplName) == nil {
		return "", fmt.Errorf("template %s not found", tmplName)
	}

	// Execute template with data
	data := map[string]interface{}{
		"Command":      command,
		"Input":        input,
		"Workspace":    workspace,
		"DetailsState": detailsState,
	}

	var buf strings.Builder
	if err := tmpl.Lookup(tmplName).Execute(&buf, data); err != nil {
		return "", fmt.Errorf("error executing template: %v", err)
	}

	return buf.String(), nil
}

// IsCommentFor reports whether body is a comment this action posted for command
// on workspace. Both must match: callers that run one job per directory pass the
// directory as the workspace, and a job must not delete another job's comment.
// Only the title line counts, so plan output that quotes a title never matches.
func IsCommentFor(body string, command Command, workspace string) bool {
	title, _, _ := strings.Cut(body, "\n")
	return strings.HasPrefix(title, fmt.Sprintf("### Terraform `%s` ", command)) &&
		strings.HasSuffix(strings.TrimSpace(title), fmt.Sprintf(" for Workspace: `%s`", workspace))
}
