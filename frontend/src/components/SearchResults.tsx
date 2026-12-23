"use client";

import { SearchableAsset } from "@/lib/api";

interface SearchResultsProps {
  results: SearchableAsset[];
  query: string;
  isLoading: boolean;
}

function HighlightText({ text, query }: { text: string; query: string }) {
  const q = query.trim();
  if (!q) return <>{text}</>;
  const regex = new RegExp(`(${q.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")})`, "gi");
  const parts = text.split(regex);
  return (
    <>
      {parts.map((part, idx) =>
        regex.test(part) ? (
          <mark key={idx} className="bg-yellow-200 dark:bg-yellow-800/60 text-inherit rounded px-0.5">
            {part}
          </mark>
        ) : (
          <span key={idx}>{part}</span>
        )
      )}
    </>
  );
}

export function SearchResults({ results, query, isLoading }: SearchResultsProps) {
  if (isLoading) {
    return (
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 py-4">
        {[1, 2, 3].map((i) => (
          <div key={i} className="h-32 rounded-lg border bg-muted/40 animate-pulse" />
        ))}
      </div>
    );
  }

  if (results.length === 0) {
    return (
      <div className="text-center py-12 border rounded-lg bg-muted/20">
        <p className="text-lg font-medium mb-1">No results found</p>
        <p className="text-sm text-muted-foreground">
          {query.trim()
            ? `No assets matched "${query.trim()}". Try a different name, owner, or tag.`
            : "No assets available."}
        </p>
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      {results.map((asset) => (
        <div
          key={asset.id}
          className="rounded-lg border bg-card p-4 shadow-sm hover:shadow-md transition-shadow"
        >
          <h3 className="font-semibold text-base mb-1">
            <HighlightText text={asset.name} query={query} />
          </h3>
          {asset.owner && (
            <p className="text-xs text-muted-foreground mb-2 truncate">
              Owner: <HighlightText text={asset.owner} query={query} />
            </p>
          )}
          {asset.tags && asset.tags.length > 0 && (
            <div className="flex flex-wrap gap-1.5 mt-2">
              {asset.tags.map((tag) => (
                <span
                  key={tag}
                  className="inline-flex items-center rounded-full bg-secondary px-2 py-0.5 text-xs font-medium"
                >
                  <HighlightText text={tag} query={query} />
                </span>
              ))}
            </div>
          )}
        </div>
      ))}
    </div>
  );
}
