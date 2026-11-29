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

export function countryFlagURL(flagCode: string): string | undefined {
  return flags.get(flagCode.toUpperCase())
}
