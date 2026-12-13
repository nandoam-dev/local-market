import Link from "next/link"
import { notFound } from "next/navigation"
import { ImageManager } from "@/components/dashboard/image-manager"
import { ProductForm } from "@/components/dashboard/product-form"
import { ApiError, apiFetch } from "@/lib/api"
import { requireSeller } from "@/lib/dashboard"
import type { Category, Product } from "@/lib/types"

export const metadata = { title: "Ubah produk" }

const UUID_RE =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export default async function EditProductPage({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  await requireSeller()
  const { id } = await params
  if (!UUID_RE.test(id)) notFound()

  let product: Product
  try {
    product = await apiFetch<Product>(`/sellers/me/products/${id}`, {
      auth: true,
    })
  } catch (e) {
    if (e instanceof ApiError && (e.status === 404 || e.status === 400))
      notFound()
    throw e
  }
  const categories = await apiFetch<Category[]>("/categories")

  return (
    <div className="space-y-6 md:p-3">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold tracking-tight">Ubah produk</h1>
        <Link
          href="/dashboard/produk"
          className="text-sm text-muted-foreground hover:text-foreground"
        >
          ← Semua produk
        </Link>
      </div>
      <div className="grid gap-10 lg:grid-cols-2">
        <ProductForm categories={categories} product={product} />
        <ImageManager productId={product.id} images={product.images ?? []} />
      </div>
    </div>
  )
}
