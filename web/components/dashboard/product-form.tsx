"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { api } from "@/lib/client-api"
import type { Category, Product } from "@/lib/types"

import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

// const selectClass =
//   "h-9 w-full rounded-md border border-input bg-background px-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring/50"

export function ProductForm({
  categories,
  product,
}: {
  categories: Category[]
  product?: Product
}) {
  const router = useRouter()
  const [error, setError] = useState<string | null>(null)
  const [saved, setSaved] = useState(false)
  const [pending, setPending] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)

  const [categoryId, setCategoryId] = useState<string | null>(
    product?.category_id != null ? String(product.category_id) : null
  )
  const [status, setStatus] = useState<string>(product?.status ?? "active")

  async function onSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setError(null)
    setSaved(false)

    const f = new FormData(e.currentTarget)
    const body = {
      title: String(f.get("title")).trim(),
      description: String(f.get("description")).trim(),
      price: Number(f.get("price")),
      stock: Number(f.get("stock")),
      category_id: String(f.get("category_id")),
      status: String(f.get("status")),
    }

    setPending(true)
    const res = product
      ? await api("PUT", `sellers/me/products/${product.id}`, body)
      : await api<{ id: string }>("POST", "sellers/me/products", body)
    setPending(false)

    if (!res.ok) return setError(res.error)

    if (product) {
      setSaved(true)
      router.refresh()
    } else {
      // go to the edit page so the seller can add photos right away
      router.push(`/dashboard/produk/${(res.data as { id: string }).id}`)
      router.refresh()
    }
  }

  async function onDelete() {
    if (!product) return
    setPending(true)
    const res = await api("DELETE", `sellers/me/products/${product.id}`)
    setPending(false)
    if (!res.ok) return setError(res.error)
    router.push("/dashboard/produk")
    router.refresh()
  }

  const categoryItems = categories.map((c) => ({
    label: c.name,
    value: String(c.id),
  }))

  const statusItems = [
    { label: "Aktif (tampil di toko)", value: "active" },
    { label: "Disembunyikan", value: "hidden" },
  ]

  return (
    <form onSubmit={onSubmit} className="space-y-5">
      <div className="space-y-2">
        <Label htmlFor="title">Nama produk</Label>
        <Input
          id="title"
          name="title"
          defaultValue={product?.title}
          maxLength={150}
          required
        />
      </div>

      <div className="space-y-2">
        <Label htmlFor="category_id">Kategori</Label>
        <Select
          name="category_id"
          items={categoryItems}
          value={categoryId}
          onValueChange={setCategoryId}
          required
        >
          <SelectTrigger id="category_id" className="w-full">
            <SelectValue placeholder="Pilih kategori" />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              <SelectLabel>Kategori</SelectLabel>
              {categoryItems.map((item) => (
                <SelectItem key={item.value} value={item.value}>
                  {item.label}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor="price">Harga (Rp)</Label>
          <Input
            id="price"
            name="price"
            type="number"
            inputMode="numeric"
            min={1}
            step={1}
            defaultValue={product?.price}
            required
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="stock">Stok</Label>
          <Input
            id="stock"
            name="stock"
            type="number"
            inputMode="numeric"
            min={0}
            step={1}
            defaultValue={product?.stock ?? 1}
            required
          />
        </div>
      </div>

      <div className="space-y-2">
        <Label htmlFor="description">Deskripsi</Label>
        <Textarea
          id="description"
          name="description"
          defaultValue={product?.description}
          rows={6}
        />
      </div>

      <div className="space-y-2">
        <Label htmlFor="status">Status</Label>
        <Select
          name="status"
          items={statusItems}
          value={status}
          onValueChange={(v) => setStatus(v ?? "active")}
        >
          <SelectTrigger id="status" className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              <SelectLabel>Status</SelectLabel>
              {statusItems.map((item) => (
                <SelectItem key={item.value} value={item.value}>
                  {item.label}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
      </div>

      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}
      {saved && (
        <p role="status" className="text-sm text-primary">
          Perubahan tersimpan.
        </p>
      )}

      <div className="flex flex-wrap items-center gap-2">
        <Button type="submit" disabled={pending}>
          {pending
            ? "Menyimpan..."
            : product
              ? "Simpan perubahan"
              : "Buat produk"}
        </Button>

        {product && !confirmDelete && (
          <Button
            type="button"
            variant="ghost"
            className="text-destructive"
            onClick={() => setConfirmDelete(true)}
          >
            Hapus produk
          </Button>
        )}
        {product && confirmDelete && (
          <>
            <span className="text-sm">Yakin? Foto ikut terhapus.</span>
            <Button
              type="button"
              variant="destructive"
              size="sm"
              onClick={onDelete}
              disabled={pending}
            >
              Ya, hapus
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={() => setConfirmDelete(false)}
            >
              Batal
            </Button>
          </>
        )}
      </div>
    </form>
  )
}
