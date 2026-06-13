export function formatDate(iso: string, opts?: Intl.DateTimeFormatOptions): string {
  if (!iso) return '—'
  return new Date(iso).toLocaleDateString('en-GB', opts ?? {
    day: '2-digit', month: 'short', year: 'numeric',
  })
}

export function formatShortDate(iso: string): string {
  if (!iso) return '—'
  return new Date(iso).toLocaleDateString('en-GB', { day: '2-digit', month: 'short' })
}

export function isOverdue(iso: string | null | undefined): boolean {
  if (!iso) return false
  return new Date(iso) < new Date()
}

export function toInputDate(iso: string | null | undefined): string {
  if (!iso) return ''
  return iso.split('T')[0]
}