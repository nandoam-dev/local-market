const idr = new Intl.NumberFormat("id-ID", {
  style: "currency",
  currency: "IDR",
  maximumFractionDigits: 0,
})

export const formatRupiah = (amount: number) => idr.format(amount) // Rp 150.000
