import { useCallback, useEffect, useRef, useState } from 'react'
import { classify, type Classification } from './api'

const EXAMPLES = [
  { n: '5', hint: 'exact: p ≡ 1, 9 (mod 20)' },
  { n: '1', hint: 'Fermat: p = x² + y²' },
  { n: '14', hint: 'necessary only' },
  { n: '-5', hint: 'indefinite: rivers' },
  { n: '1848', hint: 'largest known idoneal' },
]

type State =
  | { kind: 'idle' }
  | { kind: 'loading' }
  | { kind: 'error'; message: string }
  | { kind: 'done'; result: Classification }

function initialN(): string {
  return new URLSearchParams(window.location.search).get('n')?.trim() || '5'
}

export default function App() {
  const [input, setInput] = useState(initialN)
  const [state, setState] = useState<State>({ kind: 'idle' })
  const abortRef = useRef<AbortController | null>(null)

  const run = useCallback((n: string) => {
    const trimmed = n.trim()
    if (trimmed === '') return
    // Keep the URL shareable: /?n=14 reproduces this view.
    const url = new URL(window.location.href)
    url.searchParams.set('n', trimmed)
    window.history.replaceState(null, '', url)
    abortRef.current?.abort()
    const controller = new AbortController()
    abortRef.current = controller
    setState({ kind: 'loading' })
    classify(trimmed, controller.signal)
      .then((result) => setState({ kind: 'done', result }))
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setState({ kind: 'error', message: err instanceof Error ? err.message : String(err) })
      })
  }, [])

  useEffect(() => {
    run(initialN())
    return () => abortRef.current?.abort()
  }, [run])

  return (
    <main>
      <header>
        <h1>
          primes of the form <em>x² + n·y²</em>
        </h1>
        <p className="sub">
          genus theory on Conway's topograph — Algorithm 39 of{' '}
          <a href="https://math.berkeley.edu/~tb65536/QuadraticForms.pdf">Quadratic Forms</a>
        </p>
      </header>

      <form
        onSubmit={(e) => {
          e.preventDefault()
          run(input)
        }}
      >
        <label htmlFor="n">n =</label>
        <input
          id="n"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          inputMode="numeric"
          autoComplete="off"
          spellCheck={false}
          placeholder="any nonzero integer"
        />
        <button type="submit" disabled={state.kind === 'loading'}>
          classify
        </button>
      </form>

      <p className="examples">
        {EXAMPLES.map(({ n, hint }) => (
          <button
            key={n}
            type="button"
            className="example"
            title={hint}
            onClick={() => {
              setInput(n)
              run(n)
            }}
          >
            {n}
          </button>
        ))}
      </p>

      {state.kind === 'loading' && <p className="status">computing…</p>}
      {state.kind === 'error' && <p className="status error">{state.message}</p>}
      {state.kind === 'done' && <Result r={state.result} />}
    </main>
  )
}

function Result({ r }: { r: Classification }) {
  return (
    <>
      <section className="headline">
        <p className="congruence">
          {r.residues ? (
            <>
              p ≡ {r.residues.join(', ')}&ensp;(mod {r.modulus})
            </>
          ) : (
            <>
              {r.count} classes mod {r.modulus} (too many to list)
            </>
          )}
          <span className={r.exact ? 'badge exact' : 'badge necessary'}>
            {r.exact ? 'exact' : 'necessary only'}
          </span>
        </p>
        <p className="explain">
          {r.exact ? (
            <>
              The genus map is injective, so an odd prime p ∤ {r.discriminant} is represented by{' '}
              {r.form} <strong>if and only if</strong> it lies in these congruence classes.
            </>
          ) : (
            <>
              Several classes share a genus, so these congruence classes are necessary but not
              sufficient for an odd prime p ∤ {r.discriminant} to be represented by {r.form}.
            </>
          )}
        </p>
        <SpecialPrimes r={r} />
      </section>

      <section>
        <h2>
          class group C({r.discriminant}) — {r.classNumber} {r.classNumber === 1 ? 'class' : 'classes'},{' '}
          {r.genera} {r.genera === 1 ? 'genus' : 'genera'}
        </h2>
        <p className="chars">
          characters: {r.characters.join(', ')} (μ = {r.mu})
        </p>
        {r.classes.map((c, i) => (
          <article key={i} className="class-card">
            <h3>
              class {i + 1}: {c.form}
              <span className="genus">genus ({c.genus})</span>
              {c.principal && <span className="tag">principal</span>}
              <span className={c.ambiguous ? 'tag ok' : 'tag warn'}>
                {c.ambiguous ? 'reflection-symmetric' : 'not symmetric'}
              </span>
            </h3>
            <pre className="topograph">{c.topograph}</pre>
          </article>
        ))}
      </section>

      <section>
        <h2>algorithm steps</h2>
        <ol className="steps">
          {r.steps.map((s, i) => (
            <li key={i}>{s.replace(/^step \d+: /, '')}</li>
          ))}
        </ol>
      </section>
    </>
  )
}

function SpecialPrimes({ r }: { r: Classification }) {
  const yes = r.specialPrimes.filter((sp) => sp.represented)
  const no = r.specialPrimes.filter((sp) => !sp.represented)
  return (
    <p className="specials">
      special primes (2 and p | Δ):{' '}
      {yes.length > 0 && (
        <>
          represented — {yes.map((sp) => `${sp.p} = f${sp.witness}`).join(', ')}
          {no.length > 0 && '; '}
        </>
      )}
      {no.length > 0 && <>not represented — {no.map((sp) => sp.p).join(', ')}</>}
    </p>
  )
}
