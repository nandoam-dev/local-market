export function whatsappUrl(phone: string, text?: string) {
  let digits = phone.replace(/\D/g, "")
  if (!digits) return null
  if (digits.startsWith("0")) digits = "62" + digits.slice(1)
  const q = text ? `?text=${encodeURIComponent(text)}` : ""
  return `https://wa.me/${digits}${q}`
}
