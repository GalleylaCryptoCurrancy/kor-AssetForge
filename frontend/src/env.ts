import { z } from "zod";

export const envSchema = z.object({
  NEXT_PUBLIC_API_URL: z
    .string({
      required_error: "NEXT_PUBLIC_API_URL is required (e.g. http://localhost:8080)",
    })
    .trim()
    .min(1, "NEXT_PUBLIC_API_URL cannot be empty")
    .url("NEXT_PUBLIC_API_URL must be a valid URL (e.g. http://localhost:8080)"),
  NEXT_PUBLIC_SITE_URL: z
    .string()
    .trim()
    .url("NEXT_PUBLIC_SITE_URL must be a valid URL")
    .default("http://localhost:3000"),
  NEXT_PUBLIC_STELLAR_NETWORK: z
    .enum(["testnet", "futurenet", "mainnet", "public"])
    .default("testnet"),
  NEXT_PUBLIC_STELLAR_HORIZON_URL: z
    .string()
    .trim()
    .url("NEXT_PUBLIC_STELLAR_HORIZON_URL must be a valid URL")
    .optional(),
  NEXT_PUBLIC_WS_URL: z
    .string()
    .trim()
    .url("NEXT_PUBLIC_WS_URL must be a valid WebSocket URL")
    .optional(),
  NEXT_PUBLIC_ADDITIONAL_IMAGE_DOMAINS: z.string().trim().optional(),
  NEXT_PUBLIC_SENTRY_DSN: z.string().trim().optional(),
  NEXT_PUBLIC_GITHUB_REPO: z.string().trim().optional(),
  NEXT_PUBLIC_SUPPORT_EMAIL: z
    .string()
    .trim()
    .email("NEXT_PUBLIC_SUPPORT_EMAIL must be a valid email address")
    .optional(),
  NEXT_PUBLIC_ANALYTICS_ID: z.string().trim().optional(),
  NEXT_PUBLIC_ENABLE_FEATURE_X: z.string().trim().optional(),
});

export type Env = z.infer<typeof envSchema>;

function emptyToUndefined(value: string | undefined): string | undefined {
  return value && value.trim().length > 0 ? value : undefined;
}

export function validateEnv(
  input: Record<string, string | undefined> = {
    NEXT_PUBLIC_API_URL: emptyToUndefined(process.env.NEXT_PUBLIC_API_URL),
    NEXT_PUBLIC_SITE_URL: emptyToUndefined(process.env.NEXT_PUBLIC_SITE_URL),
    NEXT_PUBLIC_STELLAR_NETWORK: emptyToUndefined(process.env.NEXT_PUBLIC_STELLAR_NETWORK),
    NEXT_PUBLIC_STELLAR_HORIZON_URL: emptyToUndefined(
      process.env.NEXT_PUBLIC_STELLAR_HORIZON_URL
    ),
    NEXT_PUBLIC_WS_URL: emptyToUndefined(process.env.NEXT_PUBLIC_WS_URL),
    NEXT_PUBLIC_ADDITIONAL_IMAGE_DOMAINS: emptyToUndefined(
      process.env.NEXT_PUBLIC_ADDITIONAL_IMAGE_DOMAINS
    ),
    NEXT_PUBLIC_SENTRY_DSN: emptyToUndefined(process.env.NEXT_PUBLIC_SENTRY_DSN),
    NEXT_PUBLIC_GITHUB_REPO: emptyToUndefined(process.env.NEXT_PUBLIC_GITHUB_REPO),
    NEXT_PUBLIC_SUPPORT_EMAIL: emptyToUndefined(process.env.NEXT_PUBLIC_SUPPORT_EMAIL),
    NEXT_PUBLIC_ANALYTICS_ID: emptyToUndefined(process.env.NEXT_PUBLIC_ANALYTICS_ID),
    NEXT_PUBLIC_ENABLE_FEATURE_X: emptyToUndefined(process.env.NEXT_PUBLIC_ENABLE_FEATURE_X),
  }
): Env {
  const parsed = envSchema.safeParse(input);

  if (!parsed.success) {
    const details = parsed.error.issues
      .map((issue) => {
        const key = issue.path.join(".") || "environment";
        return `  - ${key}: ${issue.message}`;
      })
      .join("\n");

    throw new Error(
      `Invalid or missing frontend environment variables:\n${details}\n\n` +
        `Check frontend/.env.example and set the required variables before building.`
    );
  }

  return parsed.data;
}

export const env: Env = validateEnv();
