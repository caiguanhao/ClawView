import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import rehypeHighlight from 'rehype-highlight'
import 'highlight.js/styles/github-dark.css'
import { useMemo } from 'react'

interface MarkdownProps {
  content: string
  className?: string
}

interface FrontmatterData {
  [key: string]: any
}

function parseFrontmatter(content: string): { frontmatter: FrontmatterData | null; markdown: string } {
  const frontmatterRegex = /^---\s*\n([\s\S]*?)\n---\s*\n([\s\S]*)$/
  const match = content.match(frontmatterRegex)

  if (!match) {
    return { frontmatter: null, markdown: content }
  }

  const yamlContent = match[1]
  const markdownContent = match[2]

  try {
    const frontmatter: FrontmatterData = {}
    const lines = yamlContent.split('\n')

    for (const line of lines) {
      const colonIndex = line.indexOf(':')
      if (colonIndex > 0) {
        const key = line.substring(0, colonIndex).trim()
        const value = line.substring(colonIndex + 1).trim()
        frontmatter[key] = value
      }
    }

    return { frontmatter, markdown: markdownContent }
  } catch (error) {
    return { frontmatter: null, markdown: content }
  }
}

export default function Markdown({ content, className = '' }: MarkdownProps) {
  const { frontmatter, markdown } = useMemo(() => parseFrontmatter(content), [content])

  return (
    <div className={`markdown-content ${className}`}>
      {frontmatter && Object.keys(frontmatter).length > 0 && (
        <div className="mb-4 overflow-x-auto">
          <table className="min-w-full border border-slate-300 dark:border-slate-600 rounded">
            <tbody>
              {Object.entries(frontmatter).map(([key, value]) => (
                <tr key={key} className="border-b border-slate-200 dark:border-slate-700 last:border-b-0">
                  <td className="px-3 py-2 font-semibold bg-slate-100 dark:bg-slate-700 text-slate-700 dark:text-slate-300 border-r border-slate-300 dark:border-slate-600">
                    {key}
                  </td>
                  <td className="px-3 py-2 text-slate-600 dark:text-slate-400">
                    {typeof value === 'object' ? JSON.stringify(value) : String(value)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <div className="max-h-[500px] overflow-y-auto">
        <ReactMarkdown
          remarkPlugins={[remarkGfm]}
          rehypePlugins={[rehypeHighlight]}
          components={{
          // Style paragraphs
          p: ({ children }) => (
            <p className="mb-2 last:mb-0">{children}</p>
          ),
          // Style code blocks
          code: ({ inline, className, children, ...props }: any) => {
            return inline ? (
              <code
                className="bg-slate-200 dark:bg-slate-700 px-1 py-0.5 rounded text-sm font-mono"
                {...props}
              >
                {children}
              </code>
            ) : (
              <code className={className} {...props}>
                {children}
              </code>
            )
          },
          // Style pre blocks
          pre: ({ children }) => (
            <pre className="bg-slate-100 dark:bg-slate-800 p-3 rounded overflow-x-auto mb-2">
              {children}
            </pre>
          ),
          // Style links
          a: ({ children, href }) => (
            <a
              href={href}
              className="text-blue-600 dark:text-blue-400 hover:underline"
              target="_blank"
              rel="noopener noreferrer"
            >
              {children}
            </a>
          ),
          // Style lists
          ul: ({ children }) => (
            <ul className="list-disc list-inside mb-2 space-y-1">{children}</ul>
          ),
          ol: ({ children }) => (
            <ol className="list-decimal list-inside mb-2 space-y-1">{children}</ol>
          ),
          // Style blockquotes
          blockquote: ({ children }) => (
            <blockquote className="border-l-4 border-slate-300 dark:border-slate-600 pl-4 italic mb-2">
              {children}
            </blockquote>
          ),
          // Style headings
          h1: ({ children }) => (
            <h1 className="text-2xl font-bold mb-2">{children}</h1>
          ),
          h2: ({ children }) => (
            <h2 className="text-xl font-bold mb-2">{children}</h2>
          ),
          h3: ({ children }) => (
            <h3 className="text-lg font-bold mb-2">{children}</h3>
          ),
        }}
      >
        {markdown}
      </ReactMarkdown>
      </div>
    </div>
  )
}
