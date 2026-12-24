package terraform

import "testing"

func TestIsCommentForMatchesItsOwnComments(t *testing.T) {
	const root = "foundational/observability"

	for _, command := range []Command{CommandPlan, CommandApply, CommandFmt} {
		for _, exitCode := range []string{"0", "1"} {
			body, err := Comment(command, "No changes.", exitCode, root, "closed")
			if err != nil {
				t.Fatal(err)
			}
			if !IsCommentFor(body, command, root) {
				t.Errorf("%s with exit code %s: own comment not recognised:\n%s", command, exitCode, body)
			}
			for _, other := range []string{"foundational/management", "foundational/observability-2", "observability", "default"} {
				if IsCommentFor(body, command, other) {
					t.Errorf("%s with exit code %s: matched another root, %s", command, exitCode, other)
				}
			}
		}
	}
}

func TestIsCommentForIgnoresOtherComments(t *testing.T) {
	const title = "### Terraform `plan` Succeeded for Workspace: `a`"

	for name, body := range map[string]string{
		"another command": "### Terraform `apply` Succeeded for Workspace: `a`",
		"a quoted title":  "I read this:\n" + title,
		"empty":           "",
	} {
		if IsCommentFor(body, CommandPlan, "a") {
			t.Errorf("%s: should not match", name)
		}
	}
	if !IsCommentFor(title+"\r\nplan", CommandPlan, "a") {
		t.Error("a title ending in CRLF should match")
	}
}
