import { ProductForm } from "@/components/dashboard/product-form"
import { apiFetch } from "@/lib/api"
import { requireSeller } from "@/lib/dashboard"
import type { Category } from "@/lib/types"

export const metadata = { title: "Produk baru" }

export default async function NewProductPage() {
  await requireSeller()
  const categories = await apiFetch<Category[]>("/categories")

  return (
    <div className="max-w-xl space-y-6 md:p-3">
      <h1 className="text-2xl font-semibold tracking-tight">Produk baru</h1>
      <ProductForm categories={categories} />
      <p className="text-sm text-muted-foreground">
        Foto bisa ditambahkan setelah produk dibuat.
      </p>
    </div>
  )
}
