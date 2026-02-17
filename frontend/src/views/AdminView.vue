<template>
  <div class="flex flex-col w-full h-full bg-gray-50 overflow-hidden">
    <div class="flex-1 overflow-y-auto p-6 space-y-6">
      <!-- Header -->
      <div class="flex justify-between items-end">
        <div>
          <h2 class="text-2xl font-bold text-gray-800">Dashboard</h2>
          <p class="text-gray-500 text-sm mt-1">
            Ringkasan operasional hari ini.
          </p>
        </div>
        <div
          class="text-sm text-gray-500 bg-white px-3 py-1 rounded-full border border-gray-200 shadow-sm"
        >
          <i class="fa-regular fa-calendar mr-2"></i>
          {{ formatDate(new Date()) }}
        </div>
      </div>

      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
        <!-- Revenue Card -->
        <div
          class="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 hover:shadow-md transition relative overflow-hidden"
        >
          <div class="relative z-10">
            <p
              class="text-sm text-gray-500 font-medium uppercase tracking-wide"
            >
              Pendapatan
            </p>
            <h3 class="text-3xl font-bold text-gray-800 mt-2">
              {{ formatCurrency(dashboard?.today_revenue || 0) }}
            </h3>
            <p
              class="text-xs text-green-600 mt-2 flex items-center gap-1 font-medium"
            >
              <i class="fa-solid fa-arrow-trend-up"></i> Hari ini
            </p>
          </div>
          <div
            class="absolute right-[-10px] bottom-[-10px] opacity-10 text-teal-600 text-8xl transform -rotate-12"
          >
            <i class="fa-solid fa-wallet"></i>
          </div>
        </div>

        <!-- Orders Card -->
        <div
          class="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 hover:shadow-md transition relative overflow-hidden"
        >
          <div class="relative z-10">
            <p
              class="text-sm text-gray-500 font-medium uppercase tracking-wide"
            >
              Transaksi
            </p>
            <h3 class="text-3xl font-bold text-gray-800 mt-2">
              {{ dashboard?.today_order_count || 0 }}
            </h3>
            <p class="text-xs text-gray-400 mt-2">Order berhasil</p>
          </div>
          <div
            class="absolute right-[-10px] bottom-[-10px] opacity-10 text-blue-600 text-8xl transform -rotate-12"
          >
            <i class="fa-solid fa-receipt"></i>
          </div>
        </div>

        <!-- Low Stock Card -->
        <div
          class="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 hover:shadow-md transition relative overflow-hidden"
        >
          <div class="relative z-10">
            <p
              class="text-sm text-gray-500 font-medium uppercase tracking-wide"
            >
              Perlu Restock
            </p>
            <h3 class="text-3xl font-bold text-gray-800 mt-2">
              {{ dashboard?.low_stock_count || 0 }}
            </h3>
            <p class="text-xs text-orange-600 mt-2 font-medium">
              Item stok rendah
            </p>
          </div>
          <div
            class="absolute right-[-10px] bottom-[-10px] opacity-10 text-orange-600 text-8xl transform -rotate-12"
          >
            <i class="fa-solid fa-box-open"></i>
          </div>
        </div>
      </div>

      <!-- Management Sections -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Stock Table -->
        <div
          class="lg:col-span-2 bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden flex flex-col"
        >
          <div
            class="p-5 border-b border-gray-100 flex justify-between items-center"
          >
            <h3 class="font-bold text-gray-800">Manajemen Produk</h3>
            <div class="flex gap-2">
              <button
                @click="openReportExport"
                class="px-3 py-2 text-sm bg-gray-100 text-gray-700 rounded-lg hover:bg-gray-200 transition flex items-center gap-2"
              >
                <i class="fa-solid fa-file-pdf"></i>
                Export Laporan
              </button>
              <button
                @click="openProductForm()"
                class="px-3 py-2 text-sm bg-teal-600 text-white rounded-lg hover:bg-teal-700 transition flex items-center gap-2"
              >
                <i class="fa-solid fa-plus"></i>
                Tambah Produk
              </button>
            </div>
          </div>
          <div class="overflow-x-auto flex-grow">
            <table class="w-full text-left border-collapse">
              <thead
                class="bg-gradient-to-r from-teal-500 to-teal-600 text-white text-xs uppercase font-bold tracking-wider sticky top-0"
              >
                <tr>
                  <th class="p-4 pl-6">Produk</th>
                  <th class="p-4">Kategori</th>
                  <th class="p-4 text-center">Stok</th>
                  <th class="p-4 text-center">Tindakan</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 text-sm">
                <tr
                  v-for="product in products"
                  :key="product.id"
                  class="hover:bg-gradient-to-r hover:from-teal-50 hover:to-blue-50 hover:shadow-sm transition-all duration-200 group"
                >
                  <td class="p-4 pl-6">
                    <div class="flex items-center gap-3">
                      <div
                        :class="[
                          'w-10 h-10 rounded-xl flex items-center justify-center text-white shadow-sm',
                          product.stock < 5
                            ? 'bg-gradient-to-br from-red-400 to-red-500'
                            : 'bg-gradient-to-br from-teal-400 to-teal-500',
                        ]"
                      >
                        <i class="fa-solid fa-utensils"></i>
                      </div>
                      <div>
                        <p class="font-semibold text-gray-800">{{ product.name }}</p>
                        <span
                          v-if="product.stock < 5"
                          class="text-xs text-red-600 font-medium flex items-center gap-1"
                        >
                          <i class="fa-solid fa-circle-exclamation"></i>
                          Stok rendah
                        </span>
                      </div>
                    </div>
                  </td>
                  <td class="p-4">
                    <span
                      :class="[
                        'px-3 py-1.5 rounded-full text-xs font-semibold shadow-sm',
                        getCategoryBadgeColor(
                          getCategoryName(product.category_id),
                        ),
                      ]"
                    >
                      {{ getCategoryName(product.category_id) }}
                    </span>
                  </td>
                  <td class="p-4">
                    <div
                      :class="[
                        'inline-flex items-center justify-center w-12 h-12 rounded-xl font-bold text-lg transition-all duration-200',
                        product.stock < 5
                          ? 'bg-gradient-to-br from-red-100 to-red-200 text-red-700'
                          : product.stock < 15
                            ? 'bg-gradient-to-br from-yellow-100 to-yellow-200 text-yellow-700'
                            : 'bg-gradient-to-br from-teal-100 to-teal-200 text-teal-700',
                      ]"
                    >
                      {{ product.stock }}
                    </div>
                  </td>
                  <td class="p-4">
                    <div
                      class="flex items-center justify-center gap-1.5"
                    >
                      <button
                        @click="adjustStock(product.id, -1)"
                        class="w-8 h-8 rounded-xl border border-gray-200 bg-white text-gray-600 hover:bg-gradient-to-br hover:from-red-50 hover:to-red-100 hover:text-red-600 hover:border-red-300 hover:shadow-sm transition-all duration-200 flex items-center justify-center"
                        aria-label="Kurangi stok"
                        :disabled="product.stock <= 0"
                      >
                        <i class="fa-solid fa-minus text-xs"></i>
                      </button>
                      <button
                        @click="adjustStock(product.id, 5)"
                        class="w-8 h-8 rounded-xl bg-gradient-to-br from-teal-500 to-teal-600 text-white hover:from-teal-600 hover:to-teal-700 hover:shadow-md hover:shadow-teal-200 transition-all duration-200 flex items-center justify-center"
                        aria-label="Tambah stok"
                      >
                        <i class="fa-solid fa-plus text-xs"></i>
                      </button>
                      <button
                        @click="openProductForm(product)"
                        class="w-8 h-8 rounded-xl border border-gray-200 bg-white text-gray-600 hover:bg-gradient-to-br hover:from-blue-50 hover:to-blue-100 hover:text-blue-600 hover:border-blue-300 hover:shadow-sm transition-all duration-200 flex items-center justify-center"
                        aria-label="Edit produk"
                      >
                        <i class="fa-solid fa-pen text-xs"></i>
                      </button>
                      <button
                        @click="deleteProduct(product)"
                        class="w-8 h-8 rounded-xl border border-gray-200 bg-white text-gray-600 hover:bg-gradient-to-br hover:from-red-50 hover:to-red-100 hover:text-red-600 hover:border-red-300 hover:shadow-sm transition-all duration-200 flex items-center justify-center"
                        aria-label="Hapus produk"
                      >
                        <i class="fa-solid fa-trash text-xs"></i>
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Recent Orders -->
        <div
          class="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden flex flex-col h-[500px]"
        >
          <div class="p-5 border-b border-gray-100 bg-gradient-to-r from-blue-50 to-teal-50 sticky top-0">
            <h3 class="font-bold text-gray-800 flex items-center gap-2">
              <i class="fa-solid fa-clock-rotate-left text-teal-600"></i>
              Transaksi Terbaru
            </h3>
          </div>
          <div class="overflow-y-auto flex-grow bg-gradient-to-b from-gray-50/50 to-white">
            <div
              v-if="orders.length === 0"
              class="h-full flex flex-col items-center justify-center text-gray-400"
            >
              <div class="w-16 h-16 rounded-full bg-gradient-to-br from-gray-100 to-gray-200 flex items-center justify-center mb-3">
                <i class="fa-regular fa-clock text-2xl"></i>
              </div>
              <p class="font-medium">Belum ada transaksi</p>
            </div>
            <ul class="divide-y divide-gray-100">
              <li
                v-for="order in orders"
                :key="order.id"
                class="p-4 hover:bg-gradient-to-r hover:from-blue-50/50 hover:to-teal-50/50 hover:shadow-sm transition-all duration-200 cursor-pointer group"
              >
                <div class="flex justify-between items-start mb-2">
                  <div class="flex-1">
                    <div class="flex items-center gap-2 mb-1">
                      <div
                        class="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-blue-600 flex items-center justify-center text-white shadow-sm"
                      >
                        <i class="fa-solid fa-receipt text-xs"></i>
                      </div>
                      <span class="font-bold text-gray-800 text-sm">{{
                        order.invoice_id
                      }}</span>
                    </div>
                    <div class="flex items-center gap-2 text-xs text-gray-500 ml-10">
                      <i class="fa-regular fa-clock"></i>
                      <span>{{ formatTime(order.created_at) }}</span>
                    </div>
                  </div>
                  <div
                    class="text-right"
                  >
                    <span
                      class="font-bold text-sm bg-gradient-to-r from-teal-500 to-teal-600 text-white px-3 py-1.5 rounded-xl shadow-sm shadow-teal-200"
                    >
                      {{ formatCurrency(order.total_amount) }}
                    </span>
                  </div>
                </div>
                <div class="flex gap-2 ml-10 mt-2">
                  <span
                    :class="[
                      'text-[10px] font-bold px-2.5 py-1 rounded-lg uppercase tracking-wider shadow-sm',
                      order.payment_method === 'CASH'
                        ? 'bg-gradient-to-br from-green-100 to-green-200 text-green-700'
                        : 'bg-gradient-to-br from-blue-100 to-blue-200 text-blue-700',
                    ]"
                  >
                    <i
                      :class="[
                        'mr-1',
                        order.payment_method === 'CASH'
                          ? 'fa-solid fa-money-bill-wave'
                          : 'fa-solid fa-credit-card',
                      ]"
                    ></i>
                    {{ order.payment_method }}
                  </span>
                  <span
                    :class="[
                      'text-[10px] font-bold px-2.5 py-1 rounded-lg uppercase tracking-wider shadow-sm',
                      order.status === 'PAID'
                        ? 'bg-gradient-to-br from-teal-100 to-teal-200 text-teal-700'
                        : 'bg-gradient-to-br from-gray-100 to-gray-200 text-gray-600',
                    ]"
                  >
                    <i
                      :class="[
                        'mr-1',
                        order.status === 'PAID'
                          ? 'fa-solid fa-check-circle'
                          : 'fa-solid fa-clock',
                      ]"
                    ></i>
                    {{ order.status }}
                  </span>
                </div>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from "vue";
import { storeToRefs } from "pinia";
import { useProductStore, useToastStore } from "@/stores";
import { reportService, orderService, productService } from "@/services";
import {
  formatCurrency,
  formatDate,
  formatTime,
  getCategoryBgColor,
  getCategoryBadgeColor,
} from "@/utils/helpers";

const productStore = useProductStore();
const toastStore = useToastStore();
const { products, categories } = storeToRefs(productStore);

const dashboard = ref(null);
const orders = ref([]);

function getCategoryName(categoryId) {
  const category = categories.value.find((c) => c.id === categoryId);
  return category?.name || "Lainnya";
}

async function fetchDashboard() {
  try {
    const response = await reportService.getDashboard();
    dashboard.value = response.data;
  } catch (err) {
    toastStore.error("Gagal memuat dashboard: " + err.message);
  }
}

async function fetchOrders() {
  try {
    const response = await orderService.getAll();
    orders.value = (response.data || []).slice(0, 10); // Show only last 10
  } catch (err) {
    toastStore.error("Gagal memuat transaksi: " + err.message);
  }
}

async function adjustStock(productId, amount) {
  try {
    const product = products.value.find((p) => p.id === productId);
    if (!product) return;

    if (amount > 0) {
      await productStore.addStock(productId, amount);
      toastStore.success(`Stok ${product.name} ditambah ${amount}`);
    } else {
      const newStock = Math.max(0, product.stock + amount);
      await productStore.updateStock(productId, newStock);
      toastStore.success(`Stok ${product.name} dikurangi`);
    }

    await fetchDashboard(); // Refresh dashboard
  } catch (err) {
    toastStore.error(err.message);
  }
}

function openProductForm(product = null) {
  if (window.openProductFormModal) {
    window.openProductFormModal(product);
  }
}

function openReportExport() {
  if (window.openReportExportModal) {
    window.openReportExportModal();
  }
}

async function deleteProduct(product) {
  if (!confirm(`Hapus produk "${product.name}"?`)) return;

  try {
    await productService.delete(product.id);
    toastStore.success(`Produk ${product.name} berhasil dihapus`);
    await productStore.fetchProducts();
    await fetchDashboard();
  } catch (err) {
    toastStore.error(err.message);
  }
}

onMounted(async () => {
  await Promise.all([
    fetchDashboard(),
    fetchOrders(),
    productStore.fetchProducts(),
  ]);
});
</script>
