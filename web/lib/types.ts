export type ProductImage = { id: number; url: string; position: number }
export type Product = {
  id: number
  title: string
  description: string
  price: number // rupiah, integer
  status: "active" | "hidden"
  image_url: string | null
  images?: ProductImage[]
}
export type Seller = {
  id: number
  slug: string
  shop_name: string
  city: string
}
export type Me = { user: { id: number; email: string }; seller: Seller | null }
