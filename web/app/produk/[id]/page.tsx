import type { Metadata } from "next"
import Link from "next/link"
import { notFound } from "next/navigation"
import { buttonVariants } from "@/components/ui/button"
import { whatsappUrl } from "@/lib/contact"
import { getProduct, getSeller } from "@/lib/data"

import { cn } from "@/lib/utils"
import { ProductGallery } from "@/components/products/product-gallery"
import { formatRupiah } from "@/lib/format"

type Props = { params: Promise<{ id: string }> }

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const product = await getProduct((await params).id)
  if (!product) return { title: "Produk tidak ditemukan" }
  return {
    title: product.title,
    description: product.description.slice(0, 160),
  }
}

export default async function ProductPage({ params }: Props) {
  const product = await getProduct((await params).id)
  if (!product) notFound()

  const seller = product.shop_slug ? await getSeller(product.shop_slug) : null
  const wa = seller
    ? whatsappUrl(
        seller.phone,
        `Halo, saya tertarik dengan "${product.title}". Apakah masih tersedia?`
      )
    : null
  const soldOut = product.stock === 0

  console.log("produk:", product)

  return (
    <div className="grid gap-8 p-3 lg:grid-cols-2">
      <ProductGallery images={product.images ?? []} title={product.title} />

      <div className="space-y-6">
        <div className="space-y-2">
          {product.category.name && (
            <p className="text-sm text-muted-foreground">
              {product.category.name}
            </p>
          )}
          <h1 className="text-2xl font-semibold tracking-tight">
            {product.title}
          </h1>
          <p className="text-2xl font-semibold text-primary">
            {formatRupiah(product.price)}
          </p>
          <p
            className={cn(
              "text-sm",
              soldOut ? "text-destructive" : "text-muted-foreground"
            )}
          >
            {soldOut ? "Stok habis" : `Stok: ${product.stock}`}
          </p>
        </div>

        {wa && (
          <a
            href={wa}
            target="_blank"
            rel="noopener noreferrer"
            className={cn(buttonVariants({ size: "lg" }), "w-full sm:w-auto")}
          >
            Hubungi penjual via WhatsApp
          </a>
        )}

        {product.description && (
          <section className="space-y-2">
            <h2 className="font-medium">Deskripsi</h2>
            <p className="text-sm leading-relaxed whitespace-pre-line text-muted-foreground">
              {product.description}
            </p>
          </section>
        )}

        {seller && (
          <section className="space-y-2 rounded-lg border p-4">
            <Link
              href={`/toko/${seller.slug}`}
              className="font-medium hover:underline"
            >
              {seller.shop_name}
            </Link>
            <p className="text-sm text-muted-foreground">
              {[seller.area, seller.city].filter(Boolean).join(", ")}
            </p>
            <p className="text-sm text-muted-foreground">
              {[
                seller.offers_pickup && "Ambil di tempat",
                seller.offers_delivery && "Pengiriman",
              ]
                .filter(Boolean)
                .join(" · ")}
            </p>
          </section>
        )}
      </div>
    </div>
  )
}
