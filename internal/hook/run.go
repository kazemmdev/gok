package hook

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// input is what Claude Code sends a hook on stdin.
type input struct {
	Event     string `json:"hook_event_name"`
	CWD       string `json:"cwd"`
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		Command string `json:"command"`
		Message string `json:"message"`
	} `json:"tool_input"`
	AgentType       string `json:"agent_type"`
	AgentTranscript string `json:"agent_transcript_path"`
	LastMessage     string `json:"last_assistant_message"`
	StopHookActive  bool   `json:"stop_hook_active"`
}

// RunGuard is `gok ai:guard`, a PreToolUse hook on Bash.
func RunGuard(r io.Reader, w io.Writer) error {
	var in input
	if err := json.NewDecoder(r).Decode(&in); err != nil {
		return fmt.Errorf("ai:guard reads a Claude Code hook on stdin: %w", err)
	}
	if in.ToolName != "Bash" {
		return nil
	}
	why := Guard(in.ToolInput.Command, func(dir string) string {
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(in.CWD, dir)
		}
		out, err := exec.Command("git", "-C", dir, "branch", "--show-current").Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	})
	if why == "" {
		return nil
	}
	return deny(w, "gok guard: "+why+".")
}

// RunReport is `gok ai:report`, a hook on SubagentStop and on the tool that
// hands a report back in auto mode.
func RunReport(r io.Reader, w io.Writer) error {
	var in input
	if err := json.NewDecoder(r).Decode(&in); err != nil {
		return fmt.Errorf("ai:report reads a Claude Code hook on stdin: %w", err)
	}
	if in.AgentType != "builder" && in.AgentType != "tester" {
		return nil
	}
	if in.Event == "PreToolUse" {
		if why := CheckReport(in.AgentType, in.ToolInput.Message); why != "" {
			return deny(w, why)
		}
		return nil
	}
	// One reminder is enough: a second one could keep a stuck worker running forever.
	if in.StopHookActive || handedBack(in.AgentTranscript) {
		return nil
	}
	if why := CheckReport(in.AgentType, in.LastMessage); why != "" {
		return json.NewEncoder(w).Encode(map[string]string{"decision": "block", "reason": why})
	}
	return nil
}

// handedBack reports whether the worker delivered its report through the
// SubagentHandback tool, where it was checked already.
func handedBack(transcript string) bool {
	if rest, ok := strings.CutPrefix(transcript, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			transcript = filepath.Join(home, rest)
		}
	}
	b, err := os.ReadFile(transcript)
	return err == nil && strings.Contains(string(b), `"name":"SubagentHandback"`)
}

func deny(w io.Writer, why string) error {
	return json.NewEncoder(w).Encode(map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": why,
	}})
}
