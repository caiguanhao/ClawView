/**
 * Extracts concise, human-readable content from JSONL session events.
 */

export interface ToolCallInfo {
  name: string
  arguments: Record<string, any>
}

export interface ExtractedContent {
  label: string
  text: string
  toolCalls?: ToolCallInfo[]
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

    const textContent = textBlocks.map((b: any) => b.text || '').join('\n')

    if (toolCalls.length > 0) {
      const toolCallInfos: ToolCallInfo[] = toolCalls.map((tc: any) => ({
        name: tc.name || 'unknown',
        arguments: tc.arguments || {},
      }))
      return {
        label: 'Assistant',
        text: textContent,
        toolCalls: toolCallInfos,
      }
    }

    return {
      label: 'Assistant',
      text: textContent,
    }
  }

  if (role === 'toolResult') {
    const toolName = msg.toolName || 'unknown'
    const texts = extractTextBlocks(msg.content)
    return { label: `Tool Result: ${toolName}`, text: texts }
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
