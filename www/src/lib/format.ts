// Quota fields: 0 means no limit.
export function formatGB(gb: number): string {
  if (gb === 0) return "unlimited";
  return `${gb.toFixed(gb < 10 ? 2 : 1)} GB`;
}

export function formatMB(mb: number): string {
  if (mb === 0) return "unlimited";
  return `${mb} MB`;
}

// Measured sizes (storage used): 0 means zero, never "unlimited".
export function formatSizeGB(gb: number): string {
  return `${gb.toFixed(gb < 10 ? 2 : 1)} GB`;
}

export function formatDate(iso: string | null | undefined): string {
  if (!iso) return "—";
  return new Date(iso).toLocaleString();
}

export function formatCount(n: number, limit: number): string {
  return limit === 0 ? `${n}` : `${n} / ${limit}`;
}
