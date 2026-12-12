import { cookies } from "next/headers"

const API = process.env.API_URL!

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string
  ) {
    super(message)
  }
}

export async function apiFetch<T>(
  path: string,
  init: RequestInit & { auth?: boolean } = {}
): Promise<T> {
  const headers = new Headers(init.headers)
  if (init.body) headers.set("Content-Type", "application/json")
  if (init.auth) {
    const token = (await cookies()).get("token")?.value
    if (token) headers.set("Authorization", `Bearer ${token}`)
  }
  const res = await fetch(`${API}${path}`, {
    ...init,
    headers,
    cache: "no-store",
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new ApiError(res.status, body.error ?? res.statusText)
  }
  return res.status === 204 ? (undefined as T) : res.json()
}
