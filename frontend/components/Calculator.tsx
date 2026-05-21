"use client";

import { useState } from "react";
import { calculatePacks, type CalculateResult } from "@/lib/api";

export default function Calculator() {
  const [order, setOrder] = useState("");
  const [result, setResult] = useState<CalculateResult | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setResult(null);

    const qty = parseInt(order);
    if (!qty || qty <= 0) {
      setError("Enter a valid order quantity.");
      return;
    }

    setLoading(true);
    try {
      setResult(await calculatePacks(qty));
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setLoading(false);
    }
  }

  const rows = result
    ? Object.entries(result.packs).sort((a, b) => Number(b[0]) - Number(a[0]))
    : [];

  return (
    <section className="bg-white border border-gray-200 rounded-lg p-6">
      <h2 className="text-base font-semibold mb-4">Calculate Order</h2>

      <form onSubmit={handleSubmit} className="flex gap-2 mb-4">
        <input
          type="number"
          min={1}
          value={order}
          onChange={(e) => setOrder(e.target.value)}
          placeholder="Number of items"
          className="flex-1 border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-gray-400"
        />
        <button
          type="submit"
          disabled={loading}
          className="px-4 py-2 bg-gray-900 text-white text-sm rounded hover:bg-gray-700 disabled:opacity-50 transition-colors"
        >
          {loading ? "…" : "Calculate"}
        </button>
      </form>

      {error && <p className="text-red-500 text-sm mb-3">{error}</p>}

      {result && (
        <div>
          <table className="w-full text-sm border-collapse">
            <thead>
              <tr className="border-b border-gray-200">
                <th className="text-left py-2 text-gray-500 font-medium">Pack size</th>
                <th className="text-right py-2 text-gray-500 font-medium">Quantity</th>
              </tr>
            </thead>
            <tbody>
              {rows.map(([pack, qty]) => (
                <tr key={pack} className="border-b border-gray-100 last:border-0">
                  <td className="py-2">{Number(pack).toLocaleString()}</td>
                  <td className="py-2 text-right">{qty}</td>
                </tr>
              ))}
            </tbody>
          </table>

          <div className="mt-4 flex gap-6 text-sm text-gray-500">
            <span>
              Total items:{" "}
              <span className="font-medium text-gray-900">
                {result.total_items.toLocaleString()}
              </span>
            </span>
            <span>
              Total packs:{" "}
              <span className="font-medium text-gray-900">{result.total_packs}</span>
            </span>
          </div>
        </div>
      )}
    </section>
  );
}
