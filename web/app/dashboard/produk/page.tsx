import Image from "next/image"
import Link from "next/link"
import { buttonVariants } from "@/components/ui/button"
import { apiFetch } from "@/lib/api"
import { requireSeller } from "@/lib/dashboard"
import { formatRupiah } from "@/lib/format"
import { cn } from "@/lib/utils"
import type { SellerProductRow } from "@/lib/types"

export const metadata = { title: "Produk saya" }

export default async function ProductsPage() {
  await requireSeller()
  const products = await apiFetch<SellerProductRow[]>("/sellers/me/products", {
    auth: true,
  })

  return (
    <div className="space-y-6 md:p-3">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold tracking-tight">Produk saya</h1>
        <Link href="/dashboard/produk/baru" className={cn(buttonVariants())}>
          Tambah produk
        </Link>
      </div>

      {products.length === 0 ? (
        <p className="py-12 text-center text-muted-foreground">
          Belum ada produk. Tambahkan produk pertama Anda.
        </p>
      ) : (
        <ul className="divide-y rounded-lg border">
          {products.map((p) => (
            <li key={p.id}>
              <Link
                href={`/dashboard/produk/${p.id}`}
                className="flex items-center gap-4 p-3 hover:bg-accent"
              >
                <div className="relative size-14 shrink-0 overflow-hidden rounded-md bg-muted">
                  {p.image_url && (
                    <Image
                      src={p.image_url}
                      alt=""
                      fill
                      sizes="56px"
                      className="object-cover"
                    />
                  )}
                </div>
                <div className="min-w-0 flex-1">
                  <p className="truncate font-medium">{p.title}</p>
                  <p className="text-sm text-muted-foreground">
                    {formatRupiah(p.price)} · Stok {p.stock}
                  </p>
                </div>
                <span
                  className={cn(
                    "rounded-full px-2 py-0.5 text-xs",
                    p.status === "active"
                      ? "bg-primary/10 text-primary"
                      : "bg-muted text-muted-foreground"
                  )}
                >
                  {p.status === "active" ? "Aktif" : "Disembunyikan"}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
