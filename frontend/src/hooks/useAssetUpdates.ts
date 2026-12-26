"use client"

import { useEffect } from "react"
import { useWebSocket } from "./useWebSocket"
import type { WSMessage } from "@/lib/websocket"

interface AssetUpdate {
  assetId?: number | string
  type?: string
}

export function useAssetUpdates(
  assetId?: number | string,
  onUpdate?: (message: WSMessage<AssetUpdate>) => void,
) {
  const socket = useWebSocket({ url: process.env.NEXT_PUBLIC_WS_URL ? process.env.NEXT_PUBLIC_WS_URL : null })

  useEffect(() => {
    if (!onUpdate) return
    const unsubscribeUpdated = socket.subscribe<AssetUpdate>("asset.updated", (message) => {
      if (!assetId || String(message.payload.assetId) === String(assetId)) onUpdate(message)
    })
    const unsubscribeCreated = socket.subscribe<AssetUpdate>("asset.created", (message) => {
      if (!assetId || String(message.payload.assetId) === String(assetId)) onUpdate(message)
    })
    return () => { unsubscribeUpdated(); unsubscribeCreated() }
  }, [assetId, onUpdate, socket.subscribe])

  return socket
}
