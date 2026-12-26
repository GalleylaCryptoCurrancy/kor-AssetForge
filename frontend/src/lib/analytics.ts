export interface AnalyticsEvent {
  name: string;
  properties?: Record<string, unknown>;
}

class Analytics {
  private enabled: boolean = true;

  constructor() {
    this.checkDoNotTrack();
  }

  private checkDoNotTrack() {
    if (typeof navigator !== "undefined") {
      const dnt = navigator.doNotTrack;
      if (dnt === "1" || dnt === "true") {
        this.enabled = false;
      }
    }
  }

  pageView(path: string) {
    if (!this.enabled) return;
    console.log(`Analytics: pageView - ${path}`);
    // Send to Plausible/Umami endpoint
  }

  trackEvent(event: AnalyticsEvent) {
    if (!this.enabled) return;
    console.log(`Analytics: event - ${event.name}`, event.properties);
    // Send to analytics endpoint
  }

  assetCreated(assetId: string, assetName: string) {
    this.trackEvent({
      name: "asset_created",
      properties: { asset_id: assetId, asset_name: assetName },
    });
  }

  listingCreated(listingId: string, price: number) {
    this.trackEvent({
      name: "listing_created",
      properties: { listing_id: listingId, price },
    });
  }

  assetTransferred(assetId: string, recipient: string) {
    this.trackEvent({
      name: "asset_transferred",
      properties: { asset_id: assetId, recipient },
    });
  }

  conversionFunnel(stage: string) {
    this.trackEvent({
      name: "conversion_funnel",
      properties: { stage },
    });
  }
}

export const analytics = new Analytics();
