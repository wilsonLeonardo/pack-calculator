"use client";

import { useState } from "react";
import { updatePackSizes } from "@/lib/api";

type Props = { initialSizes: number[] };

export default function PackSizes({ initialSizes }: Props) {
  const [sizes, setSizes] = useState(initialSizes);
  const [input, setInput] = useState(initialSizes.join(", "));
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [saved, setSaved] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setSaved(false);

    const parsed = input
      .split(",")
      .map((s) => parseInt(s.trim()))
      .filter((n) => !isNaN(n) && n > 0);

    if (parsed.length === 0) {
      setError("Enter at least one valid pack size.");
      return;
    }

    setLoading(true);
    try {
      const updated = await updatePackSizes(parsed);
      setSizes(updated);
      setInput(updated.join(", "));
      setSaved(true);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setLoading(false);
    }
  }

  return (
    <section className="bg-white border border-gray-200 rounded-lg p-6">
      <h2 className="text-base font-semibold mb-4">Pack Sizes</h2>

      <div className="flex flex-wrap gap-2 mb-4">
        {sizes.map((size) => (
          <span key={size} className="px-3 py-1 bg-gray-100 text-gray-700 rounded text-sm">
            {size}
          </span>
        ))}
      </div>

      <form onSubmit={handleSubmit} className="flex flex-col gap-3">
        <div>
          <label className="block text-sm text-gray-600 mb-1">
            Comma-separated values
          </label>
          <input
            type="text"
            value={input}
            onChange={(e) => { setInput(e.target.value); setSaved(false); }}
            placeholder="e.g. 250, 500, 1000, 2000, 5000"
            className="w-full border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-gray-400"
          />
        </div>

        {error && <p className="text-red-500 text-sm">{error}</p>}

        <div className="flex items-center gap-3">
          <button
            type="submit"
            disabled={loading}
            className="px-4 py-2 bg-gray-900 text-white text-sm rounded hover:bg-gray-700 disabled:opacity-50 transition-colors"
          >
            {loading ? "Saving…" : "Save"}
          </button>
          {saved && <span className="text-green-600 text-sm">Saved</span>}
        </div>
      </form>
    </section>
  );
}
