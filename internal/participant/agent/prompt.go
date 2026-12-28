package agent

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"unicode/utf8"
)

// Fragment identifies a Markdown file inside an explicitly versioned directory.
type Fragment struct {
	Version string
	File    string
}

type PromptSelection struct {
	Common   Fragment
	Role     Fragment
	Task     Fragment
	Guidance []Fragment
}

// Prompt contains validated instructions from a trusted filesystem.
type Prompt struct {
	text string
}

func (p Prompt) Text() string {
	return p.text
}

// LoadPrompt reads common, role, task and then guidance in supplied order.
func LoadPrompt(root fs.FS, selection PromptSelection) (Prompt, error) {
	if root == nil {
		return Prompt{}, errors.New("prompt filesystem is required")
	}
	fragments := []Fragment{selection.Common, selection.Role, selection.Task}
	fragments = append(fragments, selection.Guidance...)
	contents := make([]string, 0, len(fragments))
	for i, fragment := range fragments {
		if !fs.ValidPath(fragment.Version) || fragment.Version == "." ||
			strings.ContainsAny(fragment.Version, "/\\") ||
			!fs.ValidPath(fragment.File) || strings.Contains(fragment.File, "\\") ||
			path.Ext(fragment.File) != ".md" {
			return Prompt{}, fmt.Errorf("invalid prompt fragment selection at position %d", i+1)
		}
		data, err := fs.ReadFile(root, path.Join(fragment.Version, fragment.File))
		if err != nil {
			return Prompt{}, fmt.Errorf("cannot read required prompt fragment at position %d", i+1)
		}
		content := strings.TrimSpace(string(data))
		if content == "" || !utf8.Valid(data) || strings.ContainsRune(content, 0) {
			return Prompt{}, fmt.Errorf("invalid prompt fragment content at position %d", i+1)
		}
		contents = append(contents, content)
	}
	return Prompt{text: strings.Join(contents, "\n\n")}, nil
}
