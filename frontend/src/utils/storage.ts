// Tiny localStorage wrapper. Storage can throw or be empty (private windows,
// blocked site data), so every access is wrapped and has a fallback.
const PREFIX = 'volley.'

export function loadPref<T>(key: string, fallback: T): T {
  try {
    const raw = window.localStorage.getItem(PREFIX + key)
    if (raw === null) return fallback
    return JSON.parse(raw) as T
  } catch {
    return fallback
  }
}

export function savePref(key: string, value: unknown): void {
  try {
    window.localStorage.setItem(PREFIX + key, JSON.stringify(value))
  } catch {
    // ignore, prefs are a convenience only
  }
}
