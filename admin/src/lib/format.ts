export function money(cents: number): string {
  return `$${(cents / 100).toFixed(2)}`
}

export function utc(value: string): string {
  return new Date(value)
    .toISOString()
    .replace('T', ' ')
    .replace(/\.\d+Z$/, ' UTC')
}
