import cytoscape, { type Core, type ElementDefinition, type StylesheetStyle } from "cytoscape";
import { useEffect, useMemo, useRef, useState } from "react";
import type { TopographGraph } from "./types";

interface Props {
  graph: TopographGraph;
}

interface Selection {
  type: "region" | "edge";
  value?: string;
  vectorX?: string;
  vectorY?: string;
  sign?: string;
  label?: string;
  tags?: string[];
}

const styles: StylesheetStyle[] = [
  {
    selector: "node",
    style: {
      width: 58,
      height: 58,
      "background-color": "#d8e2dc",
      "border-width": 2,
      "border-color": "#5d6e67",
      label: "data(displayLabel)",
      color: "#071512",
      "font-size": 10,
      "font-weight": 700,
      "text-wrap": "wrap",
      "text-max-width": "70px",
      "text-valign": "center",
      "text-halign": "center",
    },
  },
  {
    selector: "node.positive",
    style: { "background-color": "#bce8cc", "border-color": "#2d8158" },
  },
  {
    selector: "node.negative",
    style: { "background-color": "#f4b9a9", "border-color": "#b94c32" },
  },
  {
    selector: "node.zero",
    style: {
      "background-color": "#77d5ea",
      "border-color": "#087f9b",
      "border-width": 5,
      shape: "round-diamond",
    },
  },
  {
    selector: "node.well",
    style: {
      "border-color": "#f5b942",
      "border-width": 6,
      "underlay-color": "#f5b942",
      "underlay-opacity": 0.16,
      "underlay-padding": 8,
    },
  },
  {
    selector: "edge",
    style: {
      width: 2,
      "line-color": "#61716b",
      "curve-style": "bezier",
      label: "data(displayLabel)",
      color: "#d9e9e2",
      "font-size": 9,
      "text-background-color": "#0c211c",
      "text-background-opacity": 0.88,
      "text-background-padding": "2px",
      "text-rotation": "autorotate",
    },
  },
  {
    selector: "edge.river",
    style: {
      width: 5,
      "line-color": "#4bb8d1",
      "line-style": "solid",
    },
  },
  {
    selector: "edge.shore",
    style: {
      width: 4,
      "line-color": "#85deef",
      "line-style": "dashed",
    },
  },
  {
    selector: ":selected",
    style: {
      "overlay-color": "#f5b942",
      "overlay-opacity": 0.24,
      "overlay-padding": 10,
    },
  },
];

export function TopographView({ graph }: Props) {
  const host = useRef<HTMLDivElement>(null);
  const cyRef = useRef<Core | null>(null);
  const [showLabels, setShowLabels] = useState(true);
  const [selection, setSelection] = useState<Selection | null>(null);

  const elements = useMemo<ElementDefinition[]>(() => {
    const wellNodes = new Set(graph.features.wellNodes ?? []);
    const nodes: ElementDefinition[] = graph.nodes.map((node) => ({
      group: "nodes",
      data: {
        ...node,
        displayLabel: showLabels ? `${node.value}\n(${node.vectorX}, ${node.vectorY})` : "",
      },
      position: node.position,
      classes: [node.sign, ...(node.tags ?? []), wellNodes.has(node.id) ? "well" : ""]
        .filter(Boolean)
        .join(" "),
    }));
    const edges: ElementDefinition[] = graph.edges.map((edge) => ({
      group: "edges",
      data: { ...edge, displayLabel: showLabels ? edge.label : "" },
      classes: (edge.tags ?? []).join(" "),
    }));
    return [...nodes, ...edges];
  }, [graph, showLabels]);

  useEffect(() => {
    if (!host.current) return;
    const cy = cytoscape({
      container: host.current,
      elements,
      style: styles,
      layout: { name: "preset", fit: true, padding: 48 },
      minZoom: 0.18,
      maxZoom: 3.5,
      wheelSensitivity: 0.18,
      selectionType: "single",
    });
    cy.on("tap", "node", (event) => {
      const data = event.target.data();
      setSelection({
        type: "region",
        value: data.value,
        vectorX: data.vectorX,
        vectorY: data.vectorY,
        sign: data.sign,
        tags: data.tags,
      });
    });
    cy.on("tap", "edge", (event) => {
      const data = event.target.data();
      setSelection({ type: "edge", label: data.label, tags: data.tags });
    });
    cy.on("tap", (event) => {
      if (event.target === cy) setSelection(null);
    });
    cyRef.current = cy;
    return () => {
      cy.destroy();
      cyRef.current = null;
    };
  }, [elements]);

  return (
    <section className="graph-panel" aria-label={`${graph.kind} topograph explorer`}>
      <div className="graph-toolbar">
        <div>
          <span className="eyebrow">{graph.kind} patch</span>
          <strong>{graph.nodes.length} regions · {graph.edges.length} adjacencies</strong>
        </div>
        <div className="toolbar-actions">
          <button type="button" className="ghost-button" onClick={() => setShowLabels((value) => !value)}>
            {showLabels ? "Hide labels" : "Show labels"}
          </button>
          <button type="button" className="ghost-button" onClick={() => cyRef.current?.fit(undefined, 48)}>
            Fit graph
          </button>
        </div>
      </div>
      <div className="graph-stage" ref={host} data-testid="graph-stage" />
      <div className="graph-footer">
        <div className="legend" aria-label="Graph legend">
          <span><i className="dot positive" /> positive region</span>
          <span><i className="dot negative" /> negative region</span>
          <span><i className="dot zero" /> lake / zero</span>
          <span><i className="line river" /> river</span>
        </div>
        <div className="inspector" aria-live="polite">
          {selection?.type === "region" && (
            <span>
              Region <b>{selection.value}</b> · vector ({selection.vectorX}, {selection.vectorY}) · {selection.sign}
            </span>
          )}
          {selection?.type === "edge" && (
            <span>Edge label <b>{selection.label}</b>{selection.tags?.length ? ` · ${selection.tags.join(", ")}` : ""}</span>
          )}
          {!selection && <span>Select a region or edge to inspect its exact data.</span>}
        </div>
      </div>
      {graph.truncated && <p className="graph-warning">The graph reached its safety limit; the displayed patch is truncated.</p>}
    </section>
  );
}
