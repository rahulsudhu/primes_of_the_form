import type { AnalyzeResponse } from "./types";

export async function analyzeTopograph(
  n: number,
  graphDepth: number,
  signal?: AbortSignal,
): Promise<AnalyzeResponse> {
  const response = await fetch("/api/v1/analyze", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ n, maxClasses: 512, graphDepth }),
    signal,
  });
  const data = await response.json();
  if (!response.ok) {
    throw new Error(data?.error?.message ?? "The analysis could not be completed.");
  }
  return data as AnalyzeResponse;
}
