import type { Metadata } from "next"
import { notFound } from "next/navigation"
import { buttonVariants } from "@/components/ui/button"
import { apiFetch } from "@/lib/api"
import { whatsappUrl } from "@/lib/contact"
import { getSeller } from "@/lib/data"
import { cn } from "@/lib/utils"
import type { ProductListItem } from "@/lib/types"
import { ProductCard } from "@/components/products/product-card"
import { Separator } from "@/components/ui/separator"

type Props = { params: Promise<{ slug: string }> }

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const seller = await getSeller((await params).slug)
  if (!seller) return { title: "Toko tidak ditemukan" }
  return { title: seller.shop_name, description: seller.bio.slice(0, 160) }
}

export default async function ShopPage({ params }: Props) {
  const { slug } = await params
  const seller = await getSeller(slug)
  if (!seller) notFound()

  const products = await apiFetch<ProductListItem[]>(
    `/products?seller=${encodeURIComponent(slug)}&limit=48`
  )
  const wa = whatsappUrl(
    seller.phone,
    `Halo ${seller.shop_name}, saya melihat toko Anda di Pasar Kriya.`
  )

  return (
    <div className="space-y-8 md:p-3">
      <header className="space-y-3">
        <h1 className="text-3xl font-semibold tracking-tight">
          {seller.shop_name}
        </h1>
        <p className="text-sm text-muted-foreground">
          {[seller.area, seller.city].filter(Boolean).join(", ")} ·{" "}
          {[
            seller.offers_pickup && "Ambil di tempat",
            seller.offers_delivery && "Pengiriman",
          ]
            .filter(Boolean)
            .join(" · ")}
        </p>
        {seller.bio && (
          <p className="max-w-2xl text-sm leading-relaxed whitespace-pre-line">
            {seller.bio}
          </p>
        )}
        {wa && (
          <a
            href={wa}
            target="_blank"
            rel="noopener noreferrer"
            className={cn(buttonVariants({ variant: "outline" }))}
          >
            Hubungi via WhatsApp
          </a>
        )}
      </header>

      <Separator />

      {products.length === 0 ? (
        <p className="py-12 text-center text-muted-foreground">
          Toko ini belum memiliki produk.
        </p>
      ) : (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 sm:gap-6 lg:grid-cols-4">
          {products.map((p) => (
            <ProductCard key={p.id} product={p} />
          ))}
        </div>
      )}
    </div>
  )
}
