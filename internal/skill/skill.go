// Package skill は AI エージェント向けの説明（スキル）。
//
// スキルは2つに分かれていて、`pitboard skill show` がつなげて出す。
//   - pitboard の決まりと語彙: サーバーの GET /api/v1/skill（pitboard の config/api/skill.md）。
//     サーバーを直せば、CLI を更新しなくても全員に届く。rules.md はその控えで、サーバーから取れないときに使う
//   - コマンドの使い方: usage.md。CLI の版と合う必要があるので、本体に埋め込む
//
// ~/.claude/skills/pitboard/SKILL.md には、`pitboard skill show` を実行させる入口（entry.md）だけを書く。
package skill

import (
	_ "embed"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed entry.md
var Entry string

//go:embed usage.md
var Usage string

//go:embed rules.md
var bundledRules string

var frontMatter = regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n`)

// BundledRules は同梱の控え（決まりと語彙）と、その更新日
func BundledRules() (content, updatedAt string) {
	m := frontMatter.FindStringSubmatch(bundledRules)
	if m == nil {
		return bundledRules, ""
	}
	for _, line := range strings.Split(m[1], "\n") {
		if v, ok := strings.CutPrefix(line, "updated_at:"); ok {
			updatedAt = strings.TrimSpace(v)
		}
	}
	return bundledRules[len(m[0]):], updatedAt
}

// Compose は決まりと語彙に、コマンドの使い方をつなげる
func Compose(rules string) string {
	return strings.TrimRight(rules, "\n") + "\n\n" + Usage
}

// ClaudePath は Claude Code のスキルの置き場所（~/.claude/skills/pitboard/SKILL.md）
func ClaudePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".claude", "skills", "pitboard", "SKILL.md")
}

func InstallClaude() (string, error) {
	path := ClaudePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, []byte(Entry), 0o644)
}

// ClaudeStatus は入れてあるスキルの状態。"missing"（無い）/ "outdated"（入口と違う。全文を写した古い形など）/ "ok"
func ClaudeStatus() string {
	b, err := os.ReadFile(ClaudePath())
	if err != nil {
		return "missing"
	}
	if string(b) != Entry {
		return "outdated"
	}
	return "ok"
}
