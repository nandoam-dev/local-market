"use client"

import Image from "next/image"
import { useRef, useState } from "react"
import { useRouter } from "next/navigation"
import { Button } from "@/components/ui/button"
import { api } from "@/lib/client-api"
import { uploadProductImage, validateImage } from "@/lib/upload"
import type { ProductImage } from "@/lib/types"

const MAX_IMAGES = 5

export function ImageManager({
  productId,
  images,
}: {
  productId: string
  images: ProductImage[]
}) {
  const router = useRouter()
  const inputRef = useRef<HTMLInputElement>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const remaining = MAX_IMAGES - images.length

  async function onPick(e: React.ChangeEvent<HTMLInputElement>) {
    const files = Array.from(e.target.files ?? [])
    e.target.value = "" // allow picking the same file again
    if (files.length === 0) return
    setError(null)

    if (files.length > remaining) {
      setError(
        `Maksimal ${MAX_IMAGES} foto. Anda hanya bisa menambah ${remaining} lagi.`
      )
      return
    }
    for (const file of files) {
      const invalid = validateImage(file)
      if (invalid) return setError(`${file.name}: ${invalid}`)
    }

    setBusy(true)
    try {
      for (const file of files) await uploadProductImage(productId, file) // one by one keeps the order
    } catch (err) {
      setError(err instanceof Error ? err.message : "Unggahan gagal")
    } finally {
      setBusy(false)
      router.refresh()
    }
  }

  async function onDelete(imageId: string) {
    setError(null)
    setBusy(true)
    const res = await api(
      "DELETE",
      `sellers/me/products/${productId}/images/${imageId}`
    )
    setBusy(false)
    if (!res.ok) return setError(res.error)
    router.refresh()
  }

  return (
    <section className="space-y-3">
      <div className="flex items-center justify-between">
        <h2 className="font-medium">
          Foto produk ({images.length}/{MAX_IMAGES})
        </h2>
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={busy || remaining <= 0}
          onClick={() => inputRef.current?.click()}
        >
          {busy ? "Memproses..." : "Tambah foto"}
        </Button>
        <input
          ref={inputRef}
          type="file"
          multiple
          hidden
          accept="image/jpeg,image/png,image/webp"
          onChange={onPick}
        />
      </div>

      <p className="text-xs text-muted-foreground">
        JPEG, PNG, atau WebP, maksimal 5 MB per foto. Foto pertama menjadi foto
        utama.
      </p>

      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}

      {images.length === 0 ? (
        <p className="rounded-lg border border-dashed p-8 text-center text-sm text-muted-foreground">
          Belum ada foto.
        </p>
      ) : (
        <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
          {images.map((img, i) => (
            <li key={img.id} className="space-y-1">
              <div className="relative aspect-square overflow-hidden rounded-lg bg-muted">
                <Image
                  src={img.url}
                  alt={`Foto ${i + 1}`}
                  fill
                  sizes="200px"
                  className="object-cover"
                />
                {i === 0 && (
                  <span className="absolute top-1 left-1 rounded bg-background/90 px-1.5 py-0.5 text-xs">
                    Utama
                  </span>
                )}
              </div>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="w-full text-destructive"
                disabled={busy}
                onClick={() => onDelete(img.id)}
              >
                Hapus
              </Button>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
