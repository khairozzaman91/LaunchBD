import { Suspense } from "react";
import ExplorePage from "@/components/ExplorePage";
export const metadata = { title: "Explore products" };
export default function Page() {
  return (
    <Suspense
      fallback={<div className="loading-state">Loading products...</div>}
    >
      <ExplorePage />
    </Suspense>
  );
}
