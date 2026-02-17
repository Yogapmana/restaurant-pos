<template>
  <div class="flex flex-col w-full h-full bg-gray-50 overflow-hidden">
    <div class="flex-1 overflow-y-auto p-6">
      <!-- Header -->
      <div class="mb-6">
        <h2 class="text-2xl font-bold text-gray-800">Daftar Pesanan</h2>
        <p class="text-gray-500 text-sm mt-1">
          Kelola dan pantau status pesanan
        </p>
      </div>

      <!-- Tabs -->
      <div class="mb-6 flex gap-2 border-b border-gray-200">
        <button
          @click="activeTab = 'pending'"
          :class="[
            'px-4 py-2 text-sm font-medium transition-all border-b-2',
            activeTab === 'pending'
              ? 'border-teal-600 text-teal-600'
              : 'border-transparent text-gray-500 hover:text-gray-700',
          ]"
        >
          <i class="fa-solid fa-clock mr-2"></i>
          Proses ({{ pendingOrders.length }})
        </button>
        <button
          @click="activeTab = 'completed'"
          :class="[
            'px-4 py-2 text-sm font-medium transition-all border-b-2',
            activeTab === 'completed'
              ? 'border-teal-600 text-teal-600'
              : 'border-transparent text-gray-500 hover:text-gray-700',
          ]"
        >
          <i class="fa-solid fa-check-circle mr-2"></i>
          Selesai ({{ completedOrders.length }})
        </button>
      </div>

      <!-- Orders List -->
      <div class="space-y-4">
        <!-- Empty State -->
        <div
          v-if="displayedOrders.length === 0"
          class="bg-white rounded-xl p-12 text-center"
        >
          <i class="fa-solid fa-inbox text-5xl text-gray-300 mb-4"></i>
          <p class="text-gray-500">
            {{
              activeTab === "pending"
                ? "Tidak ada pesanan yang sedang diproses"
                : "Tidak ada pesanan yang selesai"
            }}
          </p>
        </div>

        <!-- Order Cards -->
        <div
          v-for="order in displayedOrders"
          :key="order.id"
          class="bg-white rounded-xl shadow-sm border border-gray-100 p-5 hover:shadow-md transition"
        >
          <!-- Order Header -->
          <div class="flex justify-between items-start mb-4">
            <div>
              <h3 class="font-bold text-gray-800 text-lg">
                {{ order.invoice_id }}
              </h3>
              <p class="text-sm text-gray-400 mt-1">
                <i class="fa-regular fa-clock mr-1"></i>
                {{ formatDateTime(order.created_at) }}
              </p>
            </div>
            <div class="text-right">
              <span
                :class="[
                  'inline-block px-3 py-1 rounded-full text-xs font-medium',
                  order.status === 'PAID'
                    ? 'bg-green-100 text-green-700'
                    : 'bg-yellow-100 text-yellow-700',
                ]"
              >
                {{ order.status }}
              </span>
              <p class="text-lg font-bold text-teal-600 mt-2">
                {{ formatCurrency(order.total_amount) }}
              </p>
            </div>
          </div>

          <!-- Order Items -->
          <div class="border-t border-gray-100 pt-4">
            <h4 class="text-sm font-medium text-gray-600 mb-2">
              Item Pesanan:
            </h4>
            <div class="space-y-2">
              <div
                v-for="item in order.items"
                :key="item.id"
                class="flex justify-between text-sm"
              >
                <span class="text-gray-700">
                  {{ item.quantity }}x {{ item.product_name }}
                </span>
                <span class="font-medium text-gray-800">
                  {{ formatCurrency(item.subtotal) }}
                </span>
              </div>
            </div>
          </div>

          <!-- Payment Info -->
          <div
            class="border-t border-gray-100 mt-4 pt-4 flex justify-between items-center"
          >
            <div class="flex gap-2">
              <span
                :class="[
                  'px-2 py-1 rounded text-xs font-medium',
                  order.payment_method === 'CASH'
                    ? 'bg-green-100 text-green-700'
                    : 'bg-blue-100 text-blue-700',
                ]"
              >
                {{ order.payment_method }}
              </span>
            </div>
            <button
              v-if="order.status === 'PAID'"
              @click="printReceipt(order)"
              class="px-3 py-1.5 bg-gray-100 hover:bg-gray-200 text-gray-700 rounded-lg text-sm transition flex items-center gap-2"
            >
              <i class="fa-solid fa-print"></i>
              Cetak Ulang
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from "vue";
import { useToastStore } from "@/stores";
import { orderService } from "@/services";
import { formatCurrency } from "@/utils/helpers";

const toastStore = useToastStore();

const activeTab = ref("pending");
const orders = ref([]);
const loading = ref(false);

const pendingOrders = computed(() =>
  orders.value.filter((o) => o.status === "PENDING"),
);

const completedOrders = computed(() =>
  orders.value.filter((o) => o.status === "PAID"),
);

const displayedOrders = computed(() =>
  activeTab.value === "pending" ? pendingOrders.value : completedOrders.value,
);

function formatDateTime(date) {
  if (!date) return "-";
  return new Date(date).toLocaleString("id-ID", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

async function fetchOrders() {
  loading.value = true;
  try {
    const response = await orderService.getAll();
    orders.value = response.data || [];
  } catch (err) {
    toastStore.error("Gagal memuat pesanan: " + err.message);
  } finally {
    loading.value = false;
  }
}

function printReceipt(order) {
  if (window.openReceiptModal) {
    window.openReceiptModal({
      order: order,
      items: order.items,
      subtotal: order.total_amount,
      tax: 0,
      total: order.total_amount,
      paymentMethod: order.payment_method,
      cashReceived: 0,
      change: 0,
    });
  }
}

onMounted(() => {
  fetchOrders();

  // Auto refresh every 30 seconds
  const interval = setInterval(fetchOrders, 30000);

  // Listen to WebSocket events
  websocketStore.on("new_order", handleNewOrder);

  onUnmounted(() => {
    clearInterval(interval);
    websocketStore.off("new_order", handleNewOrder);
  });
});

function handleNewOrder(orderData) {
  console.log("New order received via WebSocket:", orderData);
  toastStore.success("Pesanan baru masuk!");
  fetchOrders(); // Refresh orders list
}

import { onUnmounted } from "vue";
import { useWebSocketStore } from "@/stores";

const websocketStore = useWebSocketStore();
</script>
