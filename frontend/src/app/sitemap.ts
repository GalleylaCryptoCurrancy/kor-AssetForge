import { MetadataRoute } from "next";

async function getMarketplaceListings() {
  try {
    const response = await fetch(`${process.env.NEXT_PUBLIC_API_URL}/api/assets?limit=1000`);
    const data = await response.json();
    return data.assets || [];
  } catch {
    return [];
  }
}

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const baseUrl = process.env.NEXT_PUBLIC_BASE_URL || "https://kor-assetforge.com";
  
  // Static pages
  const staticPages: MetadataRoute.Sitemap = [
    {
      url: baseUrl,
      lastModified: new Date(),
      changeFrequency: "daily",
      priority: 1,
    },
    {
      url: `${baseUrl}/marketplace`,
      lastModified: new Date(),
      changeFrequency: "hourly",
      priority: 0.9,
    },
    {
      url: `${baseUrl}/about`,
      lastModified: new Date(),
      changeFrequency: "weekly",
      priority: 0.5,
    },
    {
      url: `${baseUrl}/transactions`,
      lastModified: new Date(),
      changeFrequency: "daily",
      priority: 0.7,
    },
  ];
  
  // Dynamic marketplace listings
  const listings = await getMarketplaceListings();
  const dynamicPages: MetadataRoute.Sitemap = listings.map((listing: any) => ({
    url: `${baseUrl}/marketplace/${listing.id}`,
    lastModified: new Date(listing.updated_at),
    changeFrequency: "weekly" as const,
    priority: 0.8,
  }));
  
  return [...staticPages, ...dynamicPages];
}
