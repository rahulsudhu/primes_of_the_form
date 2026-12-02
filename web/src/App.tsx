import { FormEvent, useEffect, useMemo, useState } from "react";
import { analyzeTopograph } from "./api";
import { TopographView } from "./TopographView";
import type { AnalyzeResponse, ResultStatus, TopographClass } from "./types";

const examples = [
  { n: 5, label: "well · exact" },
  { n: 14, label: "well · necessary" },
  { n: -5, label: "river" },
  { n: -4, label: "lake" },
];

function initialN(): string {
  const value = new URLSearchParams(window.location.search).get("n");
  return value && /^-?\d+$/.test(value) ? value : "5";
}

function statusTitle(status: ResultStatus): string {
  if (status === "exact") return "Exact congruence classification";
  if (status === "necessary_only") return "Necessary congruence conditions";
  return "Congruence classification not applicable";
}

export default function App() {
  const [input, setInput] = useState(initialN);
  const [depth, setDepth] = useState(3);
  const [data, setData] = useState<AnalyzeResponse | null>(null);
  const [selectedClass, setSelectedClass] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  async function runAnalysis(raw: string, nextDepth = depth, signal?: AbortSignal) {
    if (!/^-?\d+$/.test(raw.trim())) {
      setError("Enter a whole integer, such as 5, 14, or -5.");
      return;
    }
    const n = Number(raw);
    if (!Number.isSafeInteger(n)) {
      setError("The integer is outside the browser's safe numeric range.");
      return;
    }
    setLoading(true);
    setError("");
    try {
      const result = await analyzeTopograph(n, nextDepth, signal);
      setData(result);
      setSelectedClass(0);
      const url = new URL(window.location.href);
      url.searchParams.set("n", String(n));
      window.history.replaceState({}, "", url);
    } catch (reason) {
      if (reason instanceof DOMException && reason.name === "AbortError") return;
      setError(reason instanceof Error ? reason.message : "Analysis failed.");
    } finally {
      if (!signal?.aborted) setLoading(false);
    }
  }

  useEffect(() => {
    const controller = new AbortController();
    void runAnalysis(initialN(), 3, controller.signal);
    return () => controller.abort();
    // The initial URL is read once.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function submit(event: FormEvent) {
    event.preventDefault();
    void runAnalysis(input);
  }

  const activeClass: TopographClass | undefined = data?.classes[selectedClass];
  const activeGraph = data?.topologyKind === "lake" ? data.lakeGraph : activeClass?.graph;
  const residues = data?.congruence.residues ?? [];
  const groupedConstraints = useMemo(() => data?.congruence.localConstraints ?? [], [data]);

  return (
    <main>
      <header className="hero">
        <nav className="brand" aria-label="Product">
          <span className="brand-mark">T</span>
          <span>Topograph Atlas</span>
          <span className="edition">Conway explorer</span>
        </nav>
        <div className="hero-copy">
          <p className="kicker">PRIMES · FORMS · TOPOGRAPHS</p>
          <h1>See the arithmetic<br />take shape.</h1>
          <p className="lede">
            Classify primes represented by <i>x</i>² + <i>n</i><i>y</i>², then move through
            the wells, rivers, and lakes of Conway's topograph.
          </p>
        </div>
        <form className="query-card" onSubmit={submit}>
          <label htmlFor="n-input">Choose an integer n</label>
          <div className="equation-input">
            <span><i>x</i>² +</span>
            <input
              id="n-input"
              value={input}
              onChange={(event) => setInput(event.target.value)}
              inputMode="numeric"
              aria-describedby="input-help"
            />
            <span><i>y</i>²</span>
            <button type="submit" disabled={loading}>{loading ? "Tracing…" : "Trace form"}</button>
          </div>
          <div className="query-options">
            <span id="input-help">Try a known landscape</span>
            <label>
              depth
              <select value={depth} onChange={(event) => setDepth(Number(event.target.value))}>
                {[2, 3, 4, 5].map((value) => <option key={value}>{value}</option>)}
              </select>
            </label>
          </div>
          <div className="examples">
            {examples.map((example) => (
              <button
                type="button"
                key={example.n}
                onClick={() => {
                  setInput(String(example.n));
                  void runAnalysis(String(example.n));
                }}
              >
                <b>{example.n}</b><span>{example.label}</span>
              </button>
            ))}
          </div>
        </form>
      </header>

      {error && <div className="error-banner" role="alert">{error}</div>}
      {loading && !data && <div className="loading-card">Walking the topograph…</div>}

      {data && (
        <div className="workspace">
          <section className={`result-banner status-${data.congruence.status}`} aria-labelledby="result-title">
            <div className="result-status">
              <span className="status-symbol" aria-hidden="true">
                {data.congruence.status === "exact" ? "≡" : data.congruence.status === "necessary_only" ? "⇒" : "×"}
              </span>
              <div>
                <p className="eyebrow">Final result · {data.form.display}</p>
                <h2 id="result-title">{statusTitle(data.congruence.status)}</h2>
                <p>{data.congruence.reason}</p>
              </div>
            </div>

            {data.congruence.status !== "not_applicable" ? (
              <div className="congruence">
                <div className="modulus">
                  <span>for odd primes p ∤ {data.discriminant}</span>
                  <strong>p ≡ d <small>(mod {data.congruence.modulus})</small></strong>
                </div>
                <div className="residue-list" aria-label="Congruence classes">
                  {data.congruence.enumerated
                    ? residues.map((residue) => <mark key={residue}>{residue}</mark>)
                    : <em>{data.congruence.count} classes — enumeration capped</em>}
                </div>
                <span className="count">{data.congruence.count} residue class{data.congruence.count === "1" ? "" : "es"}</span>
              </div>
            ) : (
              <div className="factorization">
                <span>factorization</span>
                <strong>({data.lake?.leftFactor})({data.lake?.rightFactor})</strong>
                <p>The zero-valued regions form lakes in the graph below.</p>
              </div>
            )}
          </section>

          <section className="atlas-section">
            <div className="section-heading">
              <div>
                <p className="eyebrow">Interactive atlas · Δ = {data.discriminant}</p>
                <h2>Explore the {data.topologyKind}</h2>
              </div>
              <p>Pan, zoom, and select any region or edge. Region labels show the represented value and lax vector.</p>
            </div>

            {data.classes.length > 0 && (
              <div className="class-tabs" role="tablist" aria-label="Topograph classes">
                {data.classes.map((item, index) => (
                  <button
                    role="tab"
                    aria-selected={selectedClass === index}
                    key={item.index}
                    onClick={() => setSelectedClass(index)}
                  >
                    <span>Class {item.index}</span>
                    <b>{item.representative.display}</b>
                    <small>
                      genus ({item.genusDisplay})
                      {item.principal ? " · principal" : ""}
                      {item.ambiguous ? " · symmetric" : " · asymmetric"}
                    </small>
                  </button>
                ))}
              </div>
            )}

            {activeClass?.river && (
              <div className="feature-strip">
                <span>river period <b>{activeClass.river.period}</b></span>
                <span>representative <b>{activeClass.representative.display}</b></span>
              </div>
            )}
            {activeClass?.well && (
              <div className="feature-strip">
                <span>{activeClass.well.double ? "double" : "simple"} well</span>
                <span>central values <b>{activeClass.well.triple.join(" · ")}</b></span>
              </div>
            )}
            {activeGraph && <TopographView graph={activeGraph} />}
          </section>

          <section className="details-grid">
            <article className="steps-card">
              <div className="card-heading">
                <p className="eyebrow">Proof trail</p>
                <h2>{data.steps.length === 1 ? "Why classification stops" : "Six steps to the result"}</h2>
              </div>
              <div className="steps">
                {data.steps.map((step) => (
                  <details key={step.key} open={step.number === 1 || step.number === 6}>
                    <summary>
                      <span>{String(step.number).padStart(2, "0")}</span>
                      <div><b>{step.title}</b><p>{step.summary}</p></div>
                    </summary>
                    {step.details && <pre>{JSON.stringify(step.details, null, 2)}</pre>}
                  </details>
                ))}
              </div>
            </article>

            <aside className="arithmetic-card">
              <div className="card-heading">
                <p className="eyebrow">Arithmetic data</p>
                <h2>Characters & exceptions</h2>
              </div>
              {data.characterSystem && (
                <dl>
                  <div><dt>Class number</dt><dd>{data.classes.length}</dd></div>
                  <div><dt>Genera</dt><dd>{data.characterSystem.numGenera}</dd></div>
                  <div><dt>Conductor</dt><dd>{data.characterSystem.conductor}</dd></div>
                  <div><dt>Characters</dt><dd>{data.characterSystem.labels.join(", ") || "trivial"}</dd></div>
                </dl>
              )}
              {groupedConstraints.length > 0 && (
                <div className="constraints">
                  <h3>Local constraints</h3>
                  {groupedConstraints.map((constraint) => (
                    <div key={constraint.character}>
                      <b>{constraint.character}</b>
                      <span>mod {constraint.modulus}: {constraint.residues.join(", ")}</span>
                    </div>
                  ))}
                </div>
              )}
              {data.specialPrimes && data.specialPrimes.length > 0 && (
                <div className="specials">
                  <h3>Special primes</h3>
                  {data.specialPrimes.map((special) => (
                    <div key={special.prime}>
                      <b>{special.prime}</b>
                      <span className={special.represented ? "yes" : "no"}>
                        {special.represented
                          ? `represented${special.witness ? ` at (${special.witness.x}, ${special.witness.y})` : ""}`
                          : "not represented"}
                      </span>
                    </div>
                  ))}
                </div>
              )}
              {data.lake && <p className="lake-note">{data.lake.explanation}</p>}
            </aside>
          </section>
        </div>
      )}
      <footer>
        <span>Topograph Atlas</span>
        <span>Exact arithmetic from the Go engine · interactive graph by Cytoscape.js</span>
      </footer>
    </main>
  );
}
