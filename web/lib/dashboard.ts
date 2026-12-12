import { redirect } from "next/navigation"
import { getMe } from "@/lib/session"

export async function requireSeller() {
  const me = await getMe()
  if (!me) redirect("/masuk?next=/dashboard")
  if (!me.seller) redirect("/dashboard") // that page shows the create-shop form
  return me.seller
}
