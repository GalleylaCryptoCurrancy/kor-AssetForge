import { fetchAssetsServer } from "@/lib/data";
import { AssetCard } from "@/components/AssetCard";

/**
 * React Server Component (no "use client") that fetches assets on the server
 * and streams them to the client, keeping interactive state isolated in AssetCard.
 */
export async function AssetList() {
  const assets = await fetchAssetsServer();

  if (assets.length === 0) {
    return (
      <p className="text-sm text-muted-foreground py-6 text-center">
        No assets available right now.
      </p>
    );
  }

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      {assets.map((asset) => (
        <AssetCard key={asset.id} asset={asset} />
      ))}
    </div>
  );
}
