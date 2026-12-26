"use client";

import { Suspense } from "react";
import { Header } from "@/components/Header";
import { SearchInput } from "@/components/SearchInput";
import { SearchResults } from "@/components/SearchResults";
import { useSearch } from "@/hooks/useSearch";
import { SearchableAsset } from "@/lib/api";

const DEFAULT_ASSETS: SearchableAsset[] = [];

function AssetsSearchContent() {
  const { query, setQuery, debouncedQuery, results, isSearching, clearSearch } =
    useSearch(DEFAULT_ASSETS, 300);

  return (
    <main className="container mx-auto px-4 py-8">
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4 mb-8">
        <div>
          <h1 className="text-3xl font-bold mb-1">Assets</h1>
          <p className="text-muted-foreground">
            Browse and search tokenized real-world assets
          </p>
        </div>
        <SearchInput
          value={query}
          onChange={setQuery}
          onClear={clearSearch}
          isLoading={isSearching}
        />
      </div>

      <SearchResults results={results} query={debouncedQuery} isLoading={isSearching} />
    </main>
  );
}

export default function AssetsPage() {
  return (
    <div className="min-h-screen bg-background">
      <Header />
      <Suspense fallback={<div className="container mx-auto px-4 py-8">Loading assets...</div>}>
        <AssetsSearchContent />
      </Suspense>
    </div>
  );
}
