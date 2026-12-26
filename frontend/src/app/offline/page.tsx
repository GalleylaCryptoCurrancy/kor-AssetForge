import type { Metadata } from "next";
import { OfflineFallback } from "./OfflineFallback";

export const metadata: Metadata = {
  title: "Offline",
  description: "You are offline. Cached content may still be available.",
};

export default function OfflinePage() {
  return <OfflineFallback />;
}
