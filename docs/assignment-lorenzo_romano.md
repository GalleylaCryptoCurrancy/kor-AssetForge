# Assignment regression notes (lorenzo-romano)

Covers #583, #579, #551 in `parkerwinner/kor-AssetForge`.

- Verify endpoint/auth changes preserve existing behavior.
- Keep documentation and fixtures consistent with the API contract.
- Include a focused test for each behavioral change before merging.

## #30 — Asset list pagination and filtering
- Verify `page`, `limit`, and filter queries return deterministic cursor/offset pages.
- Ensure total counts and `X-Next-Cursor` headers agree with returned items.
