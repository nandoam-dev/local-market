import Link from "next/link"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { cn } from "@/lib/utils"
import type { Category } from "@/lib/types"

type Props = {
  categories: Category[]
  q: string
  city: string
  category: string
}

function href(params: Record<string, string>) {
  const sp = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) if (v) sp.set(k, v)
  const s = sp.toString()
  return s ? `/?${s}` : "/"
}

export function ProductFilters({ categories, q, city, category }: Props) {
  const hasFilters = q || city || category

  return (
    <div className="space-y-4">
      <form action="/" method="GET" className="flex flex-col gap-2 sm:flex-row">
        {category && <input type="hidden" name="category" value={category} />}
        <Input
          name="q"
          defaultValue={q}
          placeholder="Cari kerajinan..."
          aria-label="Cari produk"
          className="sm:flex-1"
        />
        <Input
          name="city"
          defaultValue={city}
          placeholder="Kota"
          aria-label="Kota"
          className="sm:w-48"
        />
        <Button type="submit">Cari</Button>
      </form>

      <div className="flex flex-wrap items-center gap-2">
        <Link
          href={href({ q, city })}
          className={chip(!category)}
          aria-current={!category ? "true" : undefined}
        >
          Semua
        </Link>
        {categories.map((c) => (
          <Link
            key={c.id}
            href={href({ q, city, category: c.slug })}
            className={chip(category === c.slug)}
            aria-current={category === c.slug ? "true" : undefined}
          >
            {c.name}
          </Link>
        ))}
        {hasFilters && (
          <Link
            href="/"
            className="ml-auto text-sm text-muted-foreground hover:text-foreground"
          >
            Hapus filter
          </Link>
        )}
      </div>
    </div>
  )
}

function chip(active: boolean) {
  return cn(
    "rounded-full border px-3 py-1 text-sm transition-colors",
    active
      ? "border-primary bg-primary text-primary-foreground"
      : "hover:bg-accent hover:text-accent-foreground"
  )
}
