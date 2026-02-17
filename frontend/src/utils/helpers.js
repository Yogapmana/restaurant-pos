export function formatCurrency(value) {
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    minimumFractionDigits: 0,
  }).format(value);
}

export function formatDate(date) {
  return new Date(date).toLocaleDateString("id-ID", {
    weekday: "long",
    year: "numeric",
    month: "long",
    day: "numeric",
  });
}

export function formatTime(date) {
  return new Date(date).toLocaleTimeString("id-ID", {
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function getCategoryIcon(categoryName) {
  const name = categoryName?.toLowerCase() || "";
  if (name.includes("makanan")) return "fa-solid fa-utensils";
  if (name.includes("appetizer")) return "fa-solid fa-cookie-bite";
  if (name.includes("minuman")) return "fa-solid fa-glass-water";
  return "fa-solid fa-box";
}

export function getCategoryColor(categoryName) {
  const name = categoryName?.toLowerCase() || "";
  if (name.includes("makanan")) return "text-orange-500";
  if (name.includes("appetizer")) return "text-purple-500";
  if (name.includes("minuman")) return "text-blue-500";
  return "text-gray-500";
}

export function getCategoryBgColor(categoryName) {
  const name = categoryName?.toLowerCase() || "";
  if (name.includes("makanan"))
    return "bg-orange-50 text-orange-700 border-orange-100";
  if (name.includes("appetizer"))
    return "bg-purple-50 text-purple-700 border-purple-100";
  if (name.includes("minuman"))
    return "bg-blue-50 text-blue-700 border-blue-100";
  return "bg-gray-50 text-gray-700 border-gray-100";
}

export function getCategoryBadgeColor(categoryName) {
  const name = categoryName?.toLowerCase() || "";
  if (name.includes("makanan"))
    return "bg-gradient-to-br from-orange-100 to-orange-200 text-orange-700";
  if (name.includes("appetizer"))
    return "bg-gradient-to-br from-purple-100 to-purple-200 text-purple-700";
  if (name.includes("minuman"))
    return "bg-gradient-to-br from-blue-100 to-blue-200 text-blue-700";
  return "bg-gradient-to-br from-gray-100 to-gray-200 text-gray-700";
}
