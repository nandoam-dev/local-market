import type { ProductImage } from "@/lib/types"

const ALLOWED_TYPES = ["image/jpeg", "image/png", "image/webp"]
const MAX_SIZE = 5 * 1024 * 1024 // 5 MB, same as the API

async function errorMessage(res: Response, fallback: string) {
  const body = await res.json().catch(() => null)
  return body?.error ?? fallback
}

export function validateImage(file: File): string | null {
  if (!ALLOWED_TYPES.includes(file.type))
    return "Format harus JPEG, PNG, atau WebP"
  if (file.size > MAX_SIZE) return "Ukuran gambar maksimal 5 MB"
  return null
}

export async function uploadProductImage(
  productId: string,
  file: File
): Promise<ProductImage> {
  const invalid = validateImage(file)
  if (invalid) throw new Error(invalid)

  const base = `/api/proxy/sellers/me/products/${productId}/images`
  const json = { "Content-Type": "application/json" }

  // 1. ask the API for a presigned URL
  const presign = await fetch(`${base}/presign`, {
    method: "POST",
    headers: json,
    body: JSON.stringify({ content_type: file.type, size: file.size }),
  })
  if (!presign.ok)
    throw new Error(await errorMessage(presign, "Gagal menyiapkan unggahan"))
  const { upload_url, key } = await presign.json()

  // 2. send the bytes straight to MinIO (no auth header, Content-Type must match the presign)
  const put = await fetch(upload_url, {
    method: "PUT",
    headers: { "Content-Type": file.type },
    body: file,
  })
  if (!put.ok) throw new Error("Unggahan gagal")

  // 3. tell the API the object exists so it creates the DB row
  const done = await fetch(base, {
    method: "POST",
    headers: json,
    body: JSON.stringify({ key }),
  })
  if (!done.ok)
    throw new Error(await errorMessage(done, "Gagal menyimpan gambar"))
  return done.json()
}
