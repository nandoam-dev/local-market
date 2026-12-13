export type Category = { id: string; slug: string; name: string }

export type ProductImage = { id: string; url: string; position: number }

export type ProductListItem = {
  id: string
  title: string
  price: number // rupiah
  image_url: string | null
  shop_name?: string
  shop_slug?: string
  city?: string
}

export type Product = ProductListItem & {
  description: string
  stock: number
  status: "active" | "hidden"
  category_id: string
  // category_name?: string
  category: Category
  images: ProductImage[]
}

export type Seller = {
  id: string
  slug: string
  shop_name: string
  bio: string
  city: string
  area: string
  phone: string
  offers_pickup: boolean
  offers_delivery: boolean
}

export type Me = {
  user: { id: string; email: string; name?: string }
  seller: Seller | null
}

export type SellerProductRow = {
  id: string
  title: string
  price: number
  stock: number
  status: "active" | "hidden"
  image_url: string | null
}
