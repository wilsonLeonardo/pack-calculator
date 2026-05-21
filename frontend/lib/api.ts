export type CalculateResult = {
  packs: Record<string, number>;
  total_items: number;
  total_packs: number;
};

export async function getPackSizes(): Promise<number[]> {
  const res = await fetch("/api/packs", { cache: "no-store" });
  if (!res.ok) throw new Error("Failed to fetch pack sizes");
  const data = await res.json();
  return data.pack_sizes as number[];
}

export async function updatePackSizes(sizes: number[]): Promise<number[]> {
  const res = await fetch("/api/packs", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ pack_sizes: sizes }),
  });
  if (!res.ok) {
    const err = await res.json();
    throw new Error(err.error ?? "Failed to update pack sizes");
  }
  const data = await res.json();
  return data.pack_sizes as number[];
}

export async function calculatePacks(order: number): Promise<CalculateResult> {
  const res = await fetch("/api/calculate", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ order }),
  });
  if (!res.ok) {
    const err = await res.json();
    throw new Error(err.error ?? "Failed to calculate packs");
  }
  return res.json();
}
