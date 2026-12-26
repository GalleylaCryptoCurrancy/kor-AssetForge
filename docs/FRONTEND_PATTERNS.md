# Frontend Form Patterns

Use Zod schemas for every form. Schemas live in `frontend/src/lib/validation-schemas.ts` or `frontend/src/lib/validations/`.

```tsx
import { zodResolver } from "@hookform/resolvers/zod"
import { useForm } from "react-hook-form"
import { z } from "zod"

const schema = z.object({ name: z.string().trim().min(1) })
type FormData = z.infer<typeof schema>

const form = useForm<FormData>({
  resolver: zodResolver(schema),
  mode: "onBlur",
  defaultValues: { name: "" },
})
```

Use `useAssetForm` for asset-related forms. Associate field errors through `FormField`, preserve values after failed submissions, disable the submit button while `isSubmitting`, and show success only after the promise resolves.

Map API field errors with `setError(field, { type: "server", message })`. Map request failures to a form-level `FormAlert`.
