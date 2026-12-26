"use client";

import Image, { ImageProps } from "next/image";
import { useState } from "react";

interface OptimizedImageProps extends Omit<ImageProps, "onError"> {
  fallbackSrc?: string;
  onError?: () => void;
}

const DEFAULT_BLUR_DATA_URL =
  "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSI2NDAiIGhlaWdodD0iMzYwIiB2aWV3Qm94PSIwIDAgNjQwIDM2MCI+PHJlY3QgZmlsbD0iIzE3MjAxMSIgd2lkdGg9IjY0MCIgaGVpZ2h0PSIzNjAiLz48L3N2Zz4=";

/**
 * OptimizedImage - Wrapper around Next.js Image component with error handling
 * 
 * Provides automatic fallback handling for remote images that fail to load.
 * Supports all standard Next.js Image props plus custom fallback behavior.
 * 
 * @example
 * ```tsx
 * <OptimizedImage
 *   src="https://example.com/image.jpg"
 *   alt="Description"
 *   width={500}
 *   height={300}
 *   fallbackSrc="/placeholder.png"
 * />
 * ```
 */
export function OptimizedImage({
  src,
  fallbackSrc = "/placeholder.png",
  onError,
  placeholder = "blur",
  blurDataURL = DEFAULT_BLUR_DATA_URL,
  ...props
}: OptimizedImageProps) {
  const [imgSrc, setImgSrc] = useState<string | typeof src>(src);
  const [hasError, setHasError] = useState(false);

  const handleError = () => {
    if (!hasError) {
      setHasError(true);
      setImgSrc(fallbackSrc);
      onError?.();
    }
  };

  return (
    <Image
      {...props}
      src={imgSrc}
      placeholder={placeholder}
      blurDataURL={placeholder === "blur" ? blurDataURL : undefined}
      onError={handleError}
    />
  );
}
