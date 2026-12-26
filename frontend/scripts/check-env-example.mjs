import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const frontendDir = path.resolve(__dirname, "..");
const envTsPath = path.join(frontendDir, "src", "env.ts");
const envExamplePath = path.join(frontendDir, ".env.example");

const envTs = fs.readFileSync(envTsPath, "utf8");
const envExample = fs.readFileSync(envExamplePath, "utf8");

const schemaBlockMatch = envTs.match(/export const envSchema = z\.object\(\{([\s\S]*?)\n\}\);/);
if (!schemaBlockMatch) {
  console.error("Could not locate envSchema in frontend/src/env.ts");
  process.exit(1);
}

const schemaKeys = Array.from(
  schemaBlockMatch[1].matchAll(/^\s*(NEXT_PUBLIC_[A-Z0-9_]+)\s*:/gm),
  (m) => m[1]
);

if (schemaKeys.length === 0) {
  console.error("No NEXT_PUBLIC_* keys found in envSchema");
  process.exit(1);
}

const missing = schemaKeys.filter((key) => {
  const pattern = new RegExp(`^#?\\s*${key}=`, "m");
  return !pattern.test(envExample);
});

if (missing.length > 0) {
  console.error(
    `frontend/.env.example is missing the following envSchema variables:\n` +
      missing.map((k) => `  - ${k}`).join("\n")
  );
  process.exit(1);
}

console.log(`All ${schemaKeys.length} envSchema variables are documented in frontend/.env.example.`);
