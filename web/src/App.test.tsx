import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App";

vi.mock("./TopographView", () => ({
  TopographView: ({ graph }: { graph: { kind: string } }) => <div data-testid="mock-graph">{graph.kind} graph</div>,
}));

function responseFor(n: number) {
  const lake = n === -4;
  const necessary = n === 14;
  return {
    apiVersion: "v1",
    input: n,
    form: { a: 1, h: 0, b: n, display: `x² ${n < 0 ? "-" : "+"} ${Math.abs(n)}y²` },
    discriminant: -4 * n,
    topologyKind: lake ? "lake" : n < 0 ? "river" : "well",
    steps: [{ number: 1, key: "discriminant", title: "Discriminant", summary: "Computed.", details: {} }],
    classes: lake
      ? []
      : [{
          index: 1,
          representative: { a: 1, h: 0, b: n, display: "representative" },
          principal: true,
          ambiguous: true,
          genus: [1],
          genusDisplay: "+1",
          graph: { kind: n < 0 ? "river" : "well", depth: 3, truncated: false, nodes: [], edges: [], features: {} },
        }],
    specialPrimes: [],
    congruence: {
      status: lake ? "not_applicable" : necessary ? "necessary_only" : "exact",
      modulus: lake ? undefined : 20,
      residues: lake ? undefined : [1, 9],
      count: lake ? undefined : "2",
      enumerated: !lake,
      enumerationCap: 512,
      reason: lake ? "Factored." : necessary ? "Necessary only." : "Exact.",
    },
    lake: lake ? { root: 4, leftFactor: "x - 2y", rightFactor: "x + 2y", explanation: "Factors." } : undefined,
    lakeGraph: lake ? { kind: "lake", depth: 3, truncated: false, nodes: [], edges: [], features: {} } : undefined,
  };
}

describe("App", () => {
  beforeEach(() => {
    window.history.replaceState({}, "", "/?n=5");
    vi.stubGlobal("fetch", vi.fn(async (_url: string, options: RequestInit) => {
      const n = JSON.parse(String(options.body)).n;
      return new Response(JSON.stringify(responseFor(n)), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }));
  });

  afterEach(() => vi.unstubAllGlobals());

  it("highlights an exact result and residues", async () => {
    render(<App />);
    expect(await screen.findByRole("heading", { name: "Exact congruence classification" })).toBeInTheDocument();
    expect(screen.getByLabelText("Congruence classes")).toHaveTextContent("1");
    expect(screen.getByLabelText("Congruence classes")).toHaveTextContent("9");
    expect(screen.getByTestId("mock-graph")).toHaveTextContent("well graph");
  });

  it("switches to the lake factorization state", async () => {
    const user = userEvent.setup();
    render(<App />);
    await screen.findByRole("heading", { name: "Exact congruence classification" });
    await user.click(screen.getByRole("button", { name: /-4\s+lake/i }));
    await waitFor(() => {
      expect(screen.getByRole("heading", { name: "Congruence classification not applicable" })).toBeInTheDocument();
    });
    expect(screen.getByText("(x - 2y)(x + 2y)")).toBeInTheDocument();
    expect(screen.getByTestId("mock-graph")).toHaveTextContent("lake graph");
  });
});
