"use client";

import { useState } from "react";
import { Heart } from "lucide-react";
import { SearchableAsset } from "@/lib/api";

interface AssetCardProps {
  asset: SearchableAsset;
}

export function AssetCard({ asset }: AssetCardProps) {
  const [favorited, setFavorited] = useState(false);

  return (
    <div className="rounded-lg border bg-card p-4 shadow-sm hover:shadow-md transition-shadow">
      <div className="flex items-start justify-between gap-2">
        <div>
          <h3 className="font-semibold text-base">{asset.name}</h3>
          {asset.symbol && (
            <span className="text-xs font-mono text-muted-foreground">{asset.symbol}</span>
          )}
        </div>
        <button
          type="button"
          onClick={() => setFavorited((f) => !f)}
          aria-label={favorited ? "Remove from favorites" : "Add to favorites"}
          className="p-1.5 rounded-full hover:bg-muted text-muted-foreground"
        >
          <Heart className={`h-4 w-4 ${favorited ? "fill-red-500 text-red-500" : ""}`} />
        </button>
      </div>
      {asset.description && (
        <p className="mt-2 text-sm text-muted-foreground line-clamp-2">{asset.description}</p>
      )}
    </div>
  );
}
