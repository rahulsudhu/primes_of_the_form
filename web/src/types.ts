export type ResultStatus = "exact" | "necessary_only" | "not_applicable";

export interface Form {
  a: number;
  h: number;
  b: number;
  display: string;
}

export interface GraphNode {
  id: string;
  vectorX: string;
  vectorY: string;
  value: string;
  sign: "positive" | "negative" | "zero";
  depth: number;
  position: { x: number; y: number };
  tags?: string[];
}

export interface GraphEdge {
  id: string;
  source: string;
  target: string;
  label: string;
  tags?: string[];
}

export interface TopographGraph {
  kind: "well" | "river" | "lake";
  depth: number;
  truncated: boolean;
  nodes: GraphNode[];
  edges: GraphEdge[];
  features: {
    wellNodes?: string[];
    riverEdges?: string[];
    lakeNodes?: string[];
    shoreEdges?: string[];
    frontierNodes?: string[];
  };
}

export interface TopographClass {
  index: number;
  representative: Form;
  principal: boolean;
  ambiguous: boolean;
  genus: number[];
  genusDisplay: string;
  well?: { double: boolean; triple: [number, number, number] };
  river?: { period: number; segments: Array<{ a: number; h: number; b: number }> };
  graph: TopographGraph;
}

export interface Step {
  number: number;
  key: string;
  title: string;
  summary: string;
  details?: Record<string, unknown>;
}

export interface AnalyzeResponse {
  apiVersion: string;
  input: number;
  form: Form;
  discriminant: number;
  topologyKind: "well" | "river" | "lake";
  steps: Step[];
  classes: TopographClass[];
  characterSystem?: {
    mu: number;
    numGenera: number;
    conductor: number;
    labels: string[];
    oddPrimes: number[];
    twoAdicKind: string;
  };
  specialPrimes?: Array<{
    prime: number;
    represented: boolean;
    witness?: { x: string; y: string };
  }>;
  congruence: {
    status: ResultStatus;
    modulus?: number;
    residues?: number[];
    count?: string;
    enumerated: boolean;
    enumerationCap: number;
    targetSignature?: number[];
    characterLabels?: string[];
    localConstraints?: Array<{ character: string; modulus: number; residues: number[] }>;
    reason: string;
  };
  lake?: {
    root: number;
    leftFactor: string;
    rightFactor: string;
    explanation: string;
  };
  lakeGraph?: TopographGraph;
}
