import Image from "next/image"
import Link from "next/link"
import { formatRupiah } from "@/lib/format"
import type { ProductListItem } from "@/lib/types"

export function ProductCard({ product }: { product: ProductListItem }) {
  return (
    <Link href={`/produk/${product.id}`} className="group block space-y-2">
      <div className="relative aspect-square overflow-hidden rounded-lg bg-muted">
        {product.image_url ? (
          <Image
            src={product.image_url}
            alt={product.title}
            fill
            sizes="(min-width: 1024px) 25vw, (min-width: 640px) 33vw, 50vw"
            className="object-cover transition-transform group-hover:scale-105"
          />
        ) : (
          <div className="flex h-full items-center justify-center text-xs text-muted-foreground">
            Belum ada foto
          </div>
        )}
      </div>
      <div className="space-y-0.5">
        <h3 className="line-clamp-2 text-sm leading-snug font-medium">
          {product.title}
        </h3>
        <p className="font-semibold text-primary">
          {formatRupiah(product.price)}
        </p>
        {(product.shop_name || product.city) && (
          <p className="truncate text-xs text-muted-foreground">
            {[product.shop_name, product.city].filter(Boolean).join(" · ")}
          </p>
        )}
      </div>
    </Link>
  )
}
