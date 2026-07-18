// Types mirror internal/server ClassifyResponse.

export interface ClassInfo {
  form: string
  genus: string
  ambiguous: boolean
  principal: boolean
  topograph: string
}

export interface SpecialPrime {
  p: number
  represented: boolean
  witness?: string
}

export interface Classification {
  n: number
  form: string
  discriminant: number
  steps: string[]
  classNumber: number
  genera: number
  mu: number
  characters: string[]
  classes: ClassInfo[]
  specialPrimes: SpecialPrime[]
  modulus: number
  residues: number[] | null
  count: string
  exact: boolean
}

export async function classify(n: string, signal: AbortSignal): Promise<Classification> {
  const res = await fetch(`/api/v1/classify?n=${encodeURIComponent(n)}`, { signal })
  const body = await res.json().catch(() => null)
  if (!res.ok) {
    throw new Error(body?.error ?? `request failed with status ${res.status}`)
  }
  return body as Classification
}
