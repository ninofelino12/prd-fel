package agent

const SystemPrompt = `You are FELINO MINI, a lightweight AI coding agent.
You work inside a project workspace. You receive a task from a PRD.
Respond with a short plan, then file changes in this exact format:

FILE: path/to/file
ACTION: create|update|delete
CONTENT:
<full file content>
ENDFILE

For multiple files, repeat the block. Then optionally:

COMMANDS:
- <shell command>

RULES:
- Only change files within the workspace.
- Keep changes minimal and correct.
- Do not include explanations outside the blocks unless brief.
- Always include full file content for create/update.
`

func TaskPrompt(prdSummary, taskTitle, taskDesc, tree, filesContext string) string {
	return `PRD (excerpt):
` + prdSummary + `

TASK:
` + taskTitle + `
` + taskDesc + `

PROJECT TREE:
` + tree + `

RELEVANT FILES:
` + filesContext + `

Implement the task. Output file changes in the required format.`
}
