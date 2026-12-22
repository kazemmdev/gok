// Package hook holds the Claude Code hooks of a service's AI setup:
// `gok ai:guard` keeps agents on their own issue branch, `gok ai:report` makes
// them say what they decided.
package hook

import (
	"path"
	"regexp"
	"strings"
)

// issueBranch is a branch agents may push: <type>/<issue>-<title>.
var issueBranch = regexp.MustCompile(`^(feat|fix|chore)/[0-9]+-[A-Za-z0-9._-]+$`)

const (
	ownerMerges = "the owner merges pull requests. Leave it open and report that it is ready"
	noSkipping  = "it skips the commit checks. Fix what they report"
	pushHow     = "agents push only their issue branch: git push -u origin <type>/<issue>-<title>"
)

// Guard says why an agent may not run a shell command, or "" when it may.
// branch returns the branch checked out in dir ("" means where the command runs).
//
// It stops the mistakes an agent makes, in every spelling it is likely to use.
// It is no sandbox: a script can still do anything. A rule on main at GitHub is
// what nobody can pass.
func Guard(command string, branch func(dir string) string) string {
	return guard(command, branch, 0)
}

func guard(command string, branch func(string) string, depth int) string {
	if depth > 5 {
		return "the command is nested too deep to check. Run it directly"
	}
	moved := false // after a cd, "the current branch" is unknown
	for _, words := range commands(command) {
		words = unwrap(words)
		if len(words) == 0 {
			continue
		}
		why := ""
		switch name := path.Base(words[0]); name {
		case "cd", "pushd", "popd":
			moved = true
		case "git":
			why = guardGit(words[1:], branch, moved)
		case "gh":
			why = guardGH(words[1:])
		case "eval":
			why = guard(strings.Join(words[1:], " "), branch, depth+1)
		case "sh", "bash", "zsh", "dash":
			for i, w := range words[1:] {
				if isCluster(w, 'c') && i+2 < len(words) {
					why = guard(words[i+2], branch, depth+1)
					break
				}
			}
		}
		if why != "" {
			return why
		}
	}
	return ""
}

var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*\+?=`)

// unwrap drops what can stand in front of a command: variables, shell keywords
// and programs that run their arguments.
func unwrap(words []string) []string {
	wrapped := false
	for len(words) > 0 {
		w := words[0]
		switch path.Base(w) {
		case "if", "then", "else", "elif", "while", "until", "do", "!", "{", "time", "builtin":
			words = words[1:]
			continue
		case "xargs": // its last arguments come from stdin, which the guard cannot see
			words, wrapped = append(words[1:len(words):len(words)], "$stdin"), true
			continue
		case "command", "env", "sudo", "exec", "nohup", "nice", "timeout", "stdbuf", "caffeinate":
			words, wrapped = words[1:], true
			continue
		}
		if assignment.MatchString(w) {
			words = words[1:]
			continue
		}
		if wrapped && path.Base(w) != "git" && path.Base(w) != "gh" {
			// An option of the wrapper, or its value: look for the program behind it.
			for i, next := range words {
				if b := path.Base(next); b == "git" || b == "gh" || b == "sh" || b == "bash" || b == "zsh" {
					return words[i:]
				}
			}
		}
		return words
	}
	return nil
}

// isCluster reports whether w is a group of short options with the letter c,
// such as -lc.
func isCluster(w string, c byte) bool {
	return len(w) > 1 && w[0] == '-' && w[1] != '-' && strings.IndexByte(w[1:], c) >= 0
}

func guardGit(args []string, branch func(string) string, moved bool) string {
	dir := ""
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		a := args[0]
		switch a {
		case "-C", "-c", "--git-dir", "--work-tree", "--namespace", "--exec-path", "--config-env":
			if len(args) < 2 {
				return ""
			}
			if a == "-C" {
				if dir != "" && !path.IsAbs(args[1]) {
					args[1] = path.Join(dir, args[1])
				}
				dir = args[1]
			} else if a == "-c" || a == "--config-env" {
				if why := guardConfig(args[1]); why != "" {
					return why
				}
			} else {
				moved = true
			}
			args = args[2:]
		default:
			if strings.HasPrefix(a, "--git-dir=") {
				moved = true
			}
			if v, ok := strings.CutPrefix(a, "--config-env="); ok {
				if why := guardConfig(v); why != "" {
					return why
				}
			}
			args = args[1:]
		}
	}
	if len(args) == 0 {
		return ""
	}
	sub, rest := args[0], args[1:]
	if strings.ContainsAny(sub, "$`") {
		return "write the git command out, without a variable, so it can be checked"
	}
	switch sub {
	case "push":
		current := ""
		if !moved || path.IsAbs(dir) {
			current = branch(dir)
		}
		return guardPush(rest, current)
	case "send-pack":
		return pushHow
	case "commit", "merge", "am", "cherry-pick", "revert", "pull", "rebase":
		return guardNoVerify(sub, rest)
	case "config":
		for i, a := range rest {
			if strings.EqualFold(a, "core.hooksPath") {
				if hasAny(rest, "--unset", "--unset-all", "unset") || i+1 < len(rest) && rest[i+1] != ".githooks" {
					return noSkipping
				}
			}
			if strings.HasPrefix(strings.ToLower(a), "alias.") && i+1 < len(rest) {
				return "a git alias hides the command it runs. Write the command out"
			}
		}
	}
	return ""
}

func guardConfig(kv string) string {
	key := strings.ToLower(kv)
	switch {
	case strings.HasPrefix(key, "core.hookspath"):
		return noSkipping
	case strings.HasPrefix(key, "alias."):
		return "a git alias hides the command it runs. Write the command out"
	}
	return ""
}

func hasAny(args []string, names ...string) bool {
	for _, a := range args {
		for _, n := range names {
			if a == n {
				return true
			}
		}
	}
	return false
}

// guardNoVerify finds --no-verify, its abbreviations, and -n in a commit.
func guardNoVerify(sub string, args []string) string {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			return ""
		case len(a) >= len("--no-v") && strings.HasPrefix("--no-verify", a):
			return noSkipping
		case a == "--message" || a == "--file" || a == "--author" || a == "--date" || a == "--trailer":
			i++
		case sub == "commit" && len(a) > 1 && a[0] == '-' && a[1] != '-':
			for j := 1; j < len(a); j++ {
				if a[j] == 'n' {
					return noSkipping
				}
				if strings.IndexByte("mFCct", a[j]) >= 0 { // the rest is its value, or the next word is
					if j == len(a)-1 {
						i++
					}
					break
				}
				if a[j] == 'S' || a[j] == 'u' {
					break
				}
			}
		case sub != "commit" && a == "-m":
			i++
		}
	}
	return ""
}

func guardPush(args []string, current string) string {
	var pos []string
	for _, a := range args {
		switch a {
		case "-u", "--set-upstream", "-q", "--quiet", "-v", "--verbose", "-n", "--dry-run", "--porcelain", "--progress":
			continue
		}
		if strings.HasPrefix(a, "-") {
			return "git push " + a + " is not for agents; " + pushHow
		}
		if a == "/dev/null" || a == "1" || a == "2" { // left over from a redirection
			continue
		}
		pos = append(pos, a)
	}
	if len(pos) > 0 && pos[0] != "origin" {
		return pushHow
	}
	refs := []string{"HEAD"}
	if len(pos) > 1 {
		refs = pos[1:]
	}
	for _, ref := range refs {
		src, dst, both := strings.Cut(ref, ":")
		if !both {
			dst = src
		}
		if dst == "HEAD" || dst == "@" {
			dst = current
		}
		dst = strings.TrimPrefix(dst, "refs/heads/")
		if src == "" || !issueBranch.MatchString(dst) {
			return pushHow
		}
		if issueBranch.MatchString(current) && dst != current {
			return "this worktree is on " + current + "; push that branch and no other"
		}
	}
	return ""
}

var (
	mergePath = regexp.MustCompile(`(^|/)(pulls/[^/]+/merge|merges|merge-upstream)($|\?)`)
	refPath   = regexp.MustCompile(`(^|/)(git/refs|contents|rulesets|branches/.+/protection|branches/.+/rename)($|[/?])`)
	mergeCall = regexp.MustCompile(`(?i)mergePullRequest|enablePullRequestAutoMerge|enqueuePullRequest|mergeBranch|updateRefs?\b|createRef|deleteRef|createCommitOnBranch`)
)

func guardGH(args []string) string {
	var pos []string
	for i := 0; i < len(args); i++ {
		if args[i] == "-R" || args[i] == "--repo" {
			i++ // skip its value
		} else if !strings.HasPrefix(args[i], "-") {
			pos = append(pos, args[i])
		}
	}
	if hasAny(args[:min(len(args), 1)], "alias") {
		return "a gh alias hides the command it runs. Write the command out"
	}
	for i := 0; i+1 < len(pos); i++ { // gh -R owner/repo pr merge 12
		if pos[i] == "pr" && pos[i+1] == "merge" {
			return ownerMerges
		}
		if pos[i] == "pr" && pos[i+1] == "create" && !hasAny(args, "--draft", "-d") {
			return "open the pull request as a draft: gh pr create --draft"
		}
		if pos[i] == "issue" || pos[i] == "pr" || pos[i] == "api" {
			break
		}
	}
	if len(pos) == 0 || pos[0] != "api" {
		return ""
	}
	writes, method := false, ""
	for i, a := range args {
		switch {
		case a == "-X" || a == "--method":
			if i+1 < len(args) {
				method = args[i+1]
			}
		case strings.HasPrefix(a, "--method="):
			method = strings.TrimPrefix(a, "--method=")
		case strings.HasPrefix(a, "-X"):
			method = strings.TrimPrefix(a[2:], "=")
		case strings.HasPrefix(a, "-f") || strings.HasPrefix(a, "-F") || strings.HasPrefix(a, "--field") || strings.HasPrefix(a, "--raw-field") || strings.HasPrefix(a, "--input"):
			writes = true
		}
	}
	if method != "" {
		writes = !strings.EqualFold(method, "GET") && !strings.EqualFold(method, "HEAD")
	}
	for _, a := range args {
		if mergeCall.MatchString(a) || writes && mergePath.MatchString(a) {
			return ownerMerges
		}
		if writes && refPath.MatchString(a) {
			return "agents change branches with git, not through the API; " + pushHow
		}
	}
	if hasAny(pos, "graphql") {
		for _, a := range args {
			if strings.HasPrefix(a, "--input") || strings.Contains(a, "query=@") {
				return "write the GraphQL query in the command, so it can be checked"
			}
		}
	}
	return ""
}
