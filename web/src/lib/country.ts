const chinaLabels: Record<string, string> = {
  CN: '中国',
  TW: '中国台湾',
  HK: '中国香港',
  MO: '中国澳门',
}

const flagURLs = import.meta.glob<string>('/node_modules/country-flag-icons/3x2/*.svg', {
  eager: true,
  query: '?url',
  import: 'default',
})

const flags = new Map<string, string>()
for (const [path, url] of Object.entries(flagURLs)) {
  const filename = path.split('/').pop()
  if (filename) {
    flags.set(filename.slice(0, -4), url)
  }
}

export function countryLabel(code: string, fallback: string): string {
  const normalized = code.toUpperCase()
  if (chinaLabels[normalized]) {
    return chinaLabels[normalized]
  }
  return fallback || normalized || '未知'
}

export function countryFlagURL(code: string): string | undefined {
  const normalized = code.toUpperCase()
  if (normalized === 'TW' || normalized === 'HK' || normalized === 'MO') {
    return flags.get('CN')
  }
  return flags.get(normalized)
}
