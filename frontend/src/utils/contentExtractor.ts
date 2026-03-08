/**
 * Extracts concise, human-readable content from JSONL session events.
 */

export interface ExtractedContent {
  label: string
  text: string
}

export function extractContent(event: any): ExtractedContent {
  const type = event.type

  if (type === 'session') {
    return {
      label: 'Session',
      text: [
        event.id ? `Session: ${event.id}` : '',
        event.cwd ? `cwd: ${event.cwd}` : '',
      ].filter(Boolean).join('\n'),
    }
  }

  if (type === 'message') {
    return extractMessageContent(event)
  }

  if (type === 'custom') {
    const customType = event.customType || 'unknown'
    const dataSummary = event.data
      ? Object.keys(event.data).slice(0, 5).join(', ')
      : ''
    return {
      label: `Custom: ${customType}`,
      text: dataSummary ? `Fields: ${dataSummary}` : '',
    }
  }

  if (type === 'thinking_level_change') {
    return {
      label: 'Thinking Level',
      text: `Thinking level: ${event.thinkingLevel ?? 'unknown'}`,
    }
  }

  if (type === 'error') {
    const msg = event.error?.message || event.message || event.error || ''
    return {
      label: 'Error',
      text: typeof msg === 'string' ? msg : JSON.stringify(msg),
    }
  }

  // Unknown event type
  return {
    label: type || 'Unknown',
    text: '',
  }
}

function extractMessageContent(event: any): ExtractedContent {
  const msg = event.message
  if (!msg) return { label: 'Message', text: '' }

  const role = msg.role

  if (role === 'user') {
    const texts = extractTextBlocks(msg.content)
    return { label: 'User', text: texts }
  }

  if (role === 'assistant') {
    const content = msg.content
    if (!Array.isArray(content)) return { label: 'Assistant', text: '' }

    const textBlocks = content.filter((c: any) => c.type === 'text')
    const toolCalls = content.filter((c: any) => c.type === 'toolCall')

    if (toolCalls.length > 0) {
      const summaries = toolCalls.map((tc: any) => formatToolCall(tc))
      return { label: 'Assistant (tool call)', text: summaries.join('\n') }
    }

    return {
      label: 'Assistant',
      text: textBlocks.map((b: any) => b.text || '').join('\n'),
    }
  }

  if (role === 'toolResult') {
    const toolName = msg.toolName || 'unknown'
    const texts = extractTextBlocks(msg.content)
    const truncated = texts.length > 500 ? texts.substring(0, 500) + '...' : texts
    return { label: `Tool Result: ${toolName}`, text: truncated }
  }

  return { label: `Message (${role || 'unknown'})`, text: '' }
}

function extractTextBlocks(content: any): string {
  if (!Array.isArray(content)) return ''
  return content
    .filter((c: any) => c.type === 'text')
    .map((c: any) => c.text || '')
    .join('\n')
}

function formatToolCall(tc: any): string {
  const name = tc.name || 'unknown'
  const args = tc.arguments || {}

  // Show brief argument summary based on common tool patterns
  if (name.toLowerCase() === 'bash' && args.command) {
    return `Bash: \`${truncate(args.command, 80)}\``
  }
  if (name.toLowerCase() === 'read' && args.file_path) {
    return `Read: \`${args.file_path}\``
  }
  if (name.toLowerCase() === 'edit' && args.file_path) {
    return `Edit: \`${args.file_path}\``
  }
  if (name.toLowerCase() === 'write' && args.file_path) {
    return `Write: \`${args.file_path}\``
  }
  if (name.toLowerCase() === 'grep' && args.pattern) {
    return `Grep: \`${truncate(args.pattern, 60)}\``
  }
  if (name.toLowerCase() === 'glob' && args.pattern) {
    return `Glob: \`${truncate(args.pattern, 60)}\``
  }

  // Generic: show first string argument value
  const firstArg = Object.values(args).find((v) => typeof v === 'string')
  if (firstArg) {
    return `${name}: \`${truncate(firstArg as string, 60)}\``
  }

  return name
}

function truncate(s: string, max: number): string {
  return s.length > max ? s.substring(0, max) + '...' : s
}
