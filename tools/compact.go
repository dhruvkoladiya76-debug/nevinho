package tools

import "github.com/lucasnevespereira/nevinho/llm"

// CompactToolDefs shortens tool instructions for providers with tight
// input-token budgets. Names and schemas remain unchanged.
func CompactToolDefs(defs []llm.ToolDef) []llm.ToolDef {
	out := append([]llm.ToolDef(nil), defs...)

	for i := range out {
		switch out[i].Name {
		case "web_read":
			out[i].Description = "Fetch a public HTTP(S) page as Markdown (max 8000 chars). Use for web pages, not JSON APIs. Never retry blocked/private hosts. Retry timeout or HTTP 5xx once. Cite the URL."
		case "web_search":
			out[i].Description = "Search the web for current or niche information. Returns a summary and numbered sources. Cite each source URL. Retry timeout or HTTP 5xx once."
		case "bash":
			out[i].Description = "Run one non-interactive bash command; 2-minute timeout. No prompts or long-running processes. Never clone into / or ~; use ~/apps unless directed otherwise. rm, sudo, chmod, kill, dd, curl piped to shell, and curl output flags require approval. Paths under ~/.ssh, ~/.aws, ~/.kube, /etc, ~/.env, and files named secret, token, or password also require approval. Prefer dedicated file and search tools. Returns stdout/stderr; output over 8000 chars is tail-truncated."
		case "file_read":
			out[i].Description = "Read a file, up to 200 lines by default. Use offset to paginate. Always read a file before editing it."
		case "file_write":
			out[i].Description = "Write or replace a complete file; creates parent directories. Maximum 100KB. Requires directory approval. If result starts with NEEDS_APPROVAL:, stop and wait for the user. Report the full saved path. Prefer file_edit for small changes."
		case "file_list":
			out[i].Description = "List directory contents. Directories have a trailing slash; files include sizes. Use to inspect project structure."
		case "file_edit":
			out[i].Description = "Replace exact text in an existing file. Read first; old_text must match exactly once. Supports multiple non-overlapping edits. Requires parent-directory approval. If result starts with NEEDS_APPROVAL:, stop and wait for the user."
		case "grep":
			out[i].Description = "Search file contents using a basic regex. Returns relative path, line number, and matching text. Default limit 100; supports glob, context, and case-insensitive search."
		case "find":
			out[i].Description = "Find files or directories by case-insensitive glob. Default root is current directory, depth 8, limit 500. Never search from /. Use file_list to list a directory."
		case "schedule":
			out[i].Description = "Manage up to 10 recurring prompts: list, create, delete, pause, resume, logs. Create requires a name, cron expression, natural-language prompt, and optional IANA timezone. Minimum interval 5 minutes. Scheduled runs are read-only: no bash or writes."
		}
	}

	return out
}
