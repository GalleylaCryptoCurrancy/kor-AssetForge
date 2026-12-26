import React from "react";

interface Asset {
  id: string;
  name: string;
  description: string;
  price: number;
  images: string[];
  owner: string;
  verified: boolean;
}

interface AssetPreviewProps {
  asset: Asset;
  onPurchase?: () => void;
}

export function AssetPreview({ asset, onPurchase }: AssetPreviewProps) {
  return (
    <div className="asset-preview-modal">
      <div className="asset-gallery">
        {asset.images && asset.images.length > 0 && (
          <img src={asset.images[0]} alt={asset.name} className="main-image" />
        )}
      </div>

      <div className="asset-details">
        <h2>{asset.name}</h2>
        <p className="description">{asset.description}</p>

        <div className="metadata">
          <div className="price-section">
            <span className="label">Price:</span>
            <span className="value">${asset.price.toFixed(2)}</span>
          </div>

          <div className="owner-section">
            <span className="label">Current Owner:</span>
            <span className="value">{asset.owner}</span>
          </div>

          <div className="verification">
            {asset.verified && (
              <span className="verified-badge">✓ Blockchain Verified</span>
            )}
          </div>
        </div>

        <div className="actions">
          <button onClick={onPurchase} className="purchase-btn">
            Purchase Asset
          </button>
          <a
            href={`https://stellar.expert/explorer/public/asset/${asset.id}`}
            target="_blank"
            rel="noopener noreferrer"
          >
            View on Stellar Explorer
          </a>
        </div>
      </div>
    </div>
  );
}
