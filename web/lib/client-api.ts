export type ApiResult<T> =
  { ok: true; data: T } | { ok: false; status: number; error: string }

export async function api<T = unknown>(
  method: string,
  path: string,
  body?: unknown
): Promise<ApiResult<T>> {
  try {
    const res = await fetch(`/api/proxy/${path}`, {
      method,
      headers:
        body !== undefined ? { "Content-Type": "application/json" } : undefined,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    })
    const data = await res.json().catch(() => null)
    if (res.ok) return { ok: true, data: data as T }
    if (res.status === 401)
      return {
        ok: false,
        status: 401,
        error: "Sesi Anda berakhir. Silakan masuk lagi.",
      }
    return {
      ok: false,
      status: res.status,
      error: data?.error ?? "Terjadi kesalahan. Coba lagi.",
    }
  } catch {
    return { ok: false, status: 0, error: "Tidak dapat terhubung ke server." }
  }
}
