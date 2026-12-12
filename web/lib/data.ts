import { cache } from "react"
import { ApiError, apiFetch } from "@/lib/api"
import type { Product, Seller } from "@/lib/types"

const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

async function orNull<T>(fn: () => Promise<T>): Promise<T | null> {
  try {
    return await fn()
  } catch (e) {
    if (e instanceof ApiError && (e.status === 404 || e.status === 400)) return null
    throw e
  }
}

// cache() lets generateMetadata and the page share one API call per request
export const getProduct = cache(async (id: string) =>
  UUID_RE.test(id) ? orNull(() => apiFetch<Product>(`/products/${id}`)) : null,
)

export const getSeller = cache(async (slug: string) =>
  orNull(() => apiFetch<Seller>(`/sellers/${encodeURIComponent(slug)}`)),
)