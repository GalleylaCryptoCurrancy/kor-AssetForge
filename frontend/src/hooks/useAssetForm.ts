"use client"

import { zodResolver } from "@hookform/resolvers/zod"
import { useForm, type DefaultValues, type FieldValues, type Resolver } from "react-hook-form"
import type { ZodType, ZodTypeDef } from "zod"

export function useAssetForm<TInput extends FieldValues, TOutput extends FieldValues>(
  schema: ZodType<TOutput, ZodTypeDef, TInput>,
  defaultValues: DefaultValues<TInput>,
) {
  return useForm<TInput, unknown, TOutput>({
    resolver: zodResolver(schema) as Resolver<TInput, unknown, TOutput>,
    defaultValues,
    mode: "onBlur",
  })
}
