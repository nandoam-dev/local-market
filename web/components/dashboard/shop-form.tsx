"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { api } from "@/lib/client-api"
import type { Seller } from "@/lib/types"

export function ShopForm({ seller }: { seller?: Seller }) {
  const router = useRouter()
  const [error, setError] = useState<string | null>(null)
  const [saved, setSaved] = useState(false)
  const [pending, setPending] = useState(false)

  async function onSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setError(null)
    setSaved(false)

    const f = new FormData(e.currentTarget)
    const offers_pickup = f.get("offers_pickup") === "on"
    const offers_delivery = f.get("offers_delivery") === "on"
    if (!offers_pickup && !offers_delivery) {
      setError("Pilih minimal satu: ambil di tempat atau pengiriman.")
      return
    }

    const body = {
      shop_name: String(f.get("shop_name")).trim(),
      city: String(f.get("city")).trim(),
      area: String(f.get("area")).trim(),
      phone: String(f.get("phone")).trim(),
      bio: String(f.get("bio")).trim(),
      offers_pickup,
      offers_delivery,
    }

    setPending(true)
    const res = seller
      ? await api("PUT", "sellers/me", body)
      : await api("POST", "sellers", body)
    setPending(false)

    if (!res.ok) {
      setError(
        res.status === 409
          ? "Anda sudah memiliki toko, atau nama toko ini sudah dipakai."
          : res.error
      )
      return
    }
    if (seller) {
      setSaved(true)
      router.refresh()
    } else {
      router.push("/dashboard/produk")
      router.refresh()
    }
  }

  return (
    <form onSubmit={onSubmit} className="space-y-4">
      <div className="space-y-2">
        <Label htmlFor="shop_name">Nama toko</Label>
        <Input
          id="shop_name"
          name="shop_name"
          defaultValue={seller?.shop_name}
          maxLength={100}
          required
        />
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor="city">Kota</Label>
          <Input
            id="city"
            name="city"
            defaultValue={seller?.city}
            maxLength={100}
            required
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="area">Kecamatan / area</Label>
          <Input
            id="area"
            name="area"
            defaultValue={seller?.area}
            maxLength={100}
          />
        </div>
      </div>
      <div className="space-y-2">
        <Label htmlFor="phone">Nomor WhatsApp</Label>
        <Input
          id="phone"
          name="phone"
          type="tel"
          inputMode="tel"
          defaultValue={seller?.phone}
          placeholder="08123456789"
          maxLength={30}
          required
        />
        <p className="text-xs text-muted-foreground">
          Ditampilkan ke pembeli untuk menghubungi Anda.
        </p>
      </div>
      <div className="space-y-2">
        <Label htmlFor="bio">Tentang toko</Label>
        <Textarea id="bio" name="bio" defaultValue={seller?.bio} rows={4} />
      </div>

      <fieldset className="space-y-2">
        <legend className="text-sm font-medium">Metode serah terima</legend>
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            name="offers_pickup"
            defaultChecked={seller?.offers_pickup ?? true}
            className="size-4 accent-primary"
          />
          Ambil di tempat
        </label>
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            name="offers_delivery"
            defaultChecked={seller?.offers_delivery ?? false}
            className="size-4 accent-primary"
          />
          Pengiriman
        </label>
      </fieldset>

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

      <Button type="submit" disabled={pending}>
        {pending ? "Menyimpan..." : seller ? "Simpan perubahan" : "Buka toko"}
      </Button>
    </form>
  )
}
