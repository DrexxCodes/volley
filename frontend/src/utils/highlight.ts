// Small tokenizers and an HTML builder for the response viewer.
// Output is an HTML string with every piece of text escaped.

export interface Seg {
  t: string
  c?: string
}

export function escapeHtml(s: string): string {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

function scan(text: string, re: RegExp, classify: (m: RegExpExecArray) => string): Seg[] {
  const segs: Seg[] = []
  let last = 0
  let m: RegExpExecArray | null
  re.lastIndex = 0
  while ((m = re.exec(text)) !== null) {
    if (m[0] === '') {
      re.lastIndex++
      continue
    }
    if (m.index > last) segs.push({ t: text.slice(last, m.index) })
    segs.push({ t: m[0], c: classify(m) })
    last = m.index + m[0].length
  }
  if (last < text.length) segs.push({ t: text.slice(last) })
  return segs
}

export function tokenizeJson(text: string): Seg[] {
  const re = /("(?:\\.|[^"\\])*")(\s*:)?|(-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?)|\b(true|false)\b|\b(null)\b/g
  const out: Seg[] = []
  for (const s of scan(text, re, (m) => {
    if (m[1] !== undefined) return m[2] !== undefined ? 'tok-key' : 'tok-str'
    if (m[3] !== undefined) return 'tok-num'
    if (m[4] !== undefined) return 'tok-bool'
    return 'tok-null'
  })) {
    out.push(s)
  }
  // A key match swallows the colon; split it back out so the colon stays plain.
  const fixed: Seg[] = []
  for (const s of out) {
    if (s.c === 'tok-key') {
      const m = /^("(?:\\.|[^"\\])*")(\s*:)$/.exec(s.t)
      if (m) {
        fixed.push({ t: m[1] ?? '', c: 'tok-key' })
        fixed.push({ t: m[2] ?? '' })
        continue
      }
    }
    fixed.push(s)
  }
  return fixed
}

export function tokenizeMarkup(text: string): Seg[] {
  const re = /(<!--[\s\S]*?-->)|(<\/?[A-Za-z!?][^>]*>)/g
  return scan(text, re, (m) => (m[1] !== undefined ? 'tok-null' : 'tok-tag'))
}

export interface Rendered {
  html: string
  count: number
}

// Builds HTML from segments and wraps search matches in <mark>.
export function segsToHtml(segs: Seg[], query: string): Rendered {
  const q = query.toLowerCase()
  if (q === '') {
    return {
      html: segs.map((s) => (s.c ? `<span class="${s.c}">${escapeHtml(s.t)}</span>` : escapeHtml(s.t))).join(''),
      count: 0,
    }
  }
  const full = segs.map((s) => s.t).join('')
  const lower = full.toLowerCase()
  const ranges: Array<[number, number]> = []
  let from = 0
  while (ranges.length < 5000) {
    const i = lower.indexOf(q, from)
    if (i < 0) break
    ranges.push([i, i + q.length])
    from = i + q.length
  }
  let offset = 0
  let ri = 0
  const parts: string[] = []
  for (const s of segs) {
    const start = offset
    const end = offset + s.t.length
    let cursor = start
    let inner = ''
    while (ri < ranges.length) {
      const r = ranges[ri]
      if (!r || r[0] >= end) break
      const a = Math.max(r[0], cursor)
      const b = Math.min(r[1], end)
      if (a > cursor) inner += escapeHtml(full.slice(cursor, a))
      if (b > a) inner += '<mark>' + escapeHtml(full.slice(a, b)) + '</mark>'
      cursor = b
      if (r[1] <= end) ri++
      else break
    }
    if (cursor < end) inner += escapeHtml(full.slice(cursor, end))
    parts.push(s.c ? `<span class="${s.c}">${inner}</span>` : inner)
    offset = end
  }
  return { html: parts.join(''), count: ranges.length }
}

export function tryPrettyJson(text: string): string | null {
  try {
    return JSON.stringify(JSON.parse(text), null, 2)
  } catch {
    return null
  }
}

// Returns a message like "Unexpected token } at line 3, column 5" or null if valid.
export function jsonError(text: string): string | null {
  if (text.trim() === '') return null
  try {
    JSON.parse(text)
    return null
  } catch (e) {
    const msg = e instanceof Error ? e.message : String(e)
    const m = /position (\d+)/.exec(msg)
    if (m) {
      const pos = Number(m[1])
      const before = text.slice(0, pos)
      const line = before.split('\n').length
      const col = pos - before.lastIndexOf('\n')
      return msg.replace(/\s*\(line.*$/, '') + ' (line ' + line + ', column ' + col + ')'
    }
    return msg
  }
}

// TypeScript for the script boxes. A light tokenizer, not a parser: regex
// literals and code inside ${} in template strings are not picked apart.
export function tokenizeScript(text: string): Seg[] {
  const re =
    /(\/\/[^\n]*|\/\*[\s\S]*?(?:\*\/|$))|("(?:\\.|[^"\\\n])*"?|'(?:\\.|[^'\\\n])*'?|`(?:\\[\s\S]|[^`\\])*`?)|\b(const|let|var|function|return|if|else|for|while|do|switch|case|break|continue|new|try|catch|finally|throw|typeof|instanceof|in|of|as|type|interface|extends|class|await|async|this|delete|default)\b|\b(true|false|null|undefined|NaN)\b|\b(string|number|boolean|any|unknown|void|never|object|Record|Array)\b|\b(volley|console|JSON|Math|Date|String|Number|Object)\b|\b(\d+(?:\.\d+)?)\b|([A-Za-z_$][\w$]*)(?=\s*\()|([A-Za-z_$][\w$]*)/g
  const classes = ['tok-comment', 'tok-str', 'tok-kw', 'tok-null', 'tok-type', 'tok-type', 'tok-num', 'tok-fn']
  // The last group only swallows other names, so digits in them stay plain.
  return scan(text, re, (m) => classes.find((_, i) => m[i + 1] !== undefined) ?? '')
}
