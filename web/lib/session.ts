import { cache } from "react"
import { cookies } from "next/headers"
import { apiFetch } from "@/lib/api"
import type { Me } from "@/lib/types"

// cache() dedupes the call within one request, so the header and the
// dashboard layout can both call getMe() and hit the API only once.
export const getMe = cache(async (): Promise<Me | null> => {
  const token = (await cookies()).get("token")?.value
  if (!token) return null
  try {
    return await apiFetch<Me>("/me", { auth: true })
  } catch {
    // expired/invalid token or API down: treat as logged out so public pages still render
    return null
  }
})
