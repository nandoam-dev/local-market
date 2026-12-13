import Link from "next/link"
import { ProductCard } from "@/components/products/product-card"
import { ProductFilters } from "@/components/products/product-filters"
import { buttonVariants } from "@/components/ui/button"
import { apiFetch } from "@/lib/api"
import { cn } from "@/lib/utils"
import type { Category, ProductListItem } from "@/lib/types"

const PAGE_SIZE = 12

type SP = Record<string, string | string[] | undefined>
const first = (v: string | string[] | undefined) =>
  (Array.isArray(v) ? v[0] : v) ?? ""

export default async function HomePage({
  searchParams,
}: {
  searchParams: Promise<SP>
}) {
  const sp = await searchParams
  const q = first(sp.q).trim()
  const city = first(sp.city).trim()
  const category = first(sp.category)
  const page = Math.max(1, parseInt(first(sp.page), 10) || 1)

  const query = new URLSearchParams({
    limit: String(PAGE_SIZE + 1), // one extra row tells us whether a next page exists
    offset: String((page - 1) * PAGE_SIZE),
  })
  if (q) query.set("q", q)
  if (city) query.set("city", city)
  if (category) query.set("category", category)

  const [categories, rows] = await Promise.all([
    apiFetch<Category[]>("/categories"),
    apiFetch<ProductListItem[]>(`/products?${query}`),
  ])

  const hasNext = rows.length > PAGE_SIZE
  const products = rows.slice(0, PAGE_SIZE)

  const pageHref = (p: number) => {
    const next = new URLSearchParams()
    if (q) next.set("q", q)
    if (city) next.set("city", city)
    if (category) next.set("category", category)
    if (p > 1) next.set("page", String(p))
    const s = next.toString()
    return s ? `/?${s}` : "/"
  }

  return (
    <div className="md:p-3 space-y-8">
      <section className="space-y-2">
        <h1 className="text-3xl font-semibold tracking-tight">
          Kerajinan tangan lokal
        </h1>
        <p className="text-muted-foreground">
          Temukan karya pengrajin dari kota Anda dan sekitarnya.
        </p>
      </section>

      <ProductFilters
        categories={categories}
        q={q}
        city={city}
        category={category}
      />

      {products.length === 0 ? (
        <p className="py-16 text-center text-muted-foreground">
          Tidak ada produk yang cocok. Coba ubah kata kunci atau filter Anda.
        </p>
      ) : (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 sm:gap-6 lg:grid-cols-4">
          {products.map((p) => (
            <ProductCard key={p.id} product={p} />
          ))}
        </div>
      )}

      {(page > 1 || hasNext) && (
        <nav className="flex items-center justify-between" aria-label="Halaman">
          {page > 1 ? (
            <Link
              href={pageHref(page - 1)}
              className={cn(buttonVariants({ variant: "outline" }))}
            >
              ← Sebelumnya
            </Link>
          ) : (
            <span />
          )}
          <span className="text-sm text-muted-foreground">Halaman {page}</span>
          {hasNext ? (
            <Link
              href={pageHref(page + 1)}
              className={cn(buttonVariants({ variant: "outline" }))}
            >
              Berikutnya →
            </Link>
          ) : (
            <span />
          )}
        </nav>
      )}
    </div>
  )
}
