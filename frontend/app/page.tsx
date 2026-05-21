import { getPackSizes } from "@/lib/api";
import PackSizes from "@/components/PackSizes";
import Calculator from "@/components/Calculator";

export default async function Home() {
  let initialSizes: number[] = [250, 500, 1000, 2000, 5000];
  try {
    initialSizes = await getPackSizes();
  } catch {
    // API unreachable at render time — client will work normally
  }

  return (
    <main className="max-w-xl mx-auto px-4 py-12">
      <h1 className="text-2xl font-semibold mb-8">Pack Calculator</h1>
      <div className="flex flex-col gap-6">
        <PackSizes initialSizes={initialSizes} />
        <Calculator />
      </div>
    </main>
  );
}
