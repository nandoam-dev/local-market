import Link from "next/link"

export default function NotFound() {
  return (
    <div className="space-y-3 py-16 text-center">
      <h1 className="text-2xl font-semibold">Halaman tidak ditemukan</h1>
      <p className="text-muted-foreground">
        Produk atau toko yang Anda cari tidak tersedia.
      </p>
      <Link
        href="/"
        className="text-primary underline-offset-4 hover:underline"
      >
        Kembali ke beranda
      </Link>
    </div>
  )
}
