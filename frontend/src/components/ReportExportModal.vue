<template>
  <Transition name="fade">
    <div
      v-if="isOpen"
      class="fixed inset-0 bg-gray-900/60 backdrop-blur-sm z-50 flex items-center justify-center p-4"
      @click.self="close"
    >
      <div
        class="bg-white rounded-2xl shadow-2xl max-w-2xl w-full transform transition-all overflow-hidden max-h-[90vh] flex flex-col"
      >
        <!-- Header -->
        <div
          class="p-5 border-b border-gray-100 flex justify-between items-center bg-gray-50"
        >
          <h3 class="text-lg font-bold text-gray-800">
            Export Laporan Penjualan
          </h3>
          <button
            @click="close"
            class="text-gray-400 hover:text-gray-600 w-8 h-8 flex items-center justify-center rounded-full hover:bg-gray-200 transition"
          >
            <i class="fa-solid fa-times"></i>
          </button>
        </div>

        <!-- Date Range -->
        <div class="p-5 border-b border-gray-100">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1.5">
                Tanggal Mulai
              </label>
              <input
                v-model="startDate"
                type="date"
                class="w-full px-3 py-2 border border-gray-200 rounded-lg focus:ring-2 focus:ring-teal-500 text-sm"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1.5">
                Tanggal Akhir
              </label>
              <input
                v-model="endDate"
                type="date"
                class="w-full px-3 py-2 border border-gray-200 rounded-lg focus:ring-2 focus:ring-teal-500 text-sm"
              />
            </div>
          </div>
          <button
            @click="fetchReport"
            :disabled="loading"
            class="mt-3 px-4 py-2 bg-teal-600 text-white rounded-lg hover:bg-teal-700 transition flex items-center gap-2 text-sm"
          >
            <i v-if="loading" class="fa-solid fa-spinner animate-spin"></i>
            <i v-else class="fa-solid fa-search"></i>
            Tampilkan
          </button>
        </div>

        <!-- Report Preview -->
        <div class="flex-1 overflow-auto p-5">
          <div
            v-if="!reportData"
            class="h-48 flex items-center justify-center text-gray-400"
          >
            <div class="text-center">
              <i class="fa-solid fa-file-excel text-4xl mb-3"></i>
              <p class="text-sm">Pilih rentang tanggal untuk melihat laporan</p>
            </div>
          </div>

          <div v-else>
            <!-- Summary -->
            <div class="grid grid-cols-3 gap-3 mb-5">
              <div class="p-3 bg-teal-50 rounded-lg text-center">
                <p class="text-xs text-gray-500">Total Penjualan</p>
                <p class="font-bold text-teal-700">
                  {{ formatCurrency(reportData.total_revenue || 0) }}
                </p>
              </div>
              <div class="p-3 bg-blue-50 rounded-lg text-center">
                <p class="text-xs text-gray-500">Transaksi</p>
                <p class="font-bold text-blue-700">
                  {{ reportData.total_orders || 0 }}
                </p>
              </div>
              <div class="p-3 bg-purple-50 rounded-lg text-center">
                <p class="text-xs text-gray-500">Rata-rata</p>
                <p class="font-bold text-purple-700">
                  {{ formatCurrency(reportData.average_order || 0) }}
                </p>
              </div>
            </div>

            <!-- Orders Table -->
            <div
              v-if="reportData.orders?.length > 0"
              class="border border-gray-200 rounded-lg overflow-hidden"
            >
              <table class="w-full text-sm">
                <thead class="bg-gray-50 text-gray-600 text-xs uppercase">
                  <tr>
                    <th class="p-3 text-left">Invoice</th>
                    <th class="p-3 text-left">Tanggal</th>
                    <th class="p-3 text-left">Metode</th>
                    <th class="p-3 text-right">Total</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100">
                  <tr
                    v-for="order in reportData.orders.slice(0, 10)"
                    :key="order.id"
                  >
                    <td class="p-3 font-medium">{{ order.invoice_id }}</td>
                    <td class="p-3 text-gray-500">
                      {{ formatDateTime(order.created_at) }}
                    </td>
                    <td class="p-3">
                      <span
                        :class="[
                          'px-2 py-0.5 rounded text-xs font-medium',
                          order.payment_method === 'CASH'
                            ? 'bg-green-100 text-green-700'
                            : 'bg-blue-100 text-blue-700',
                        ]"
                      >
                        {{ order.payment_method }}
                      </span>
                    </td>
                    <td class="p-3 text-right font-medium">
                      {{ formatCurrency(order.total_amount) }}
                    </td>
                  </tr>
                </tbody>
              </table>
              <div
                v-if="reportData.orders.length > 10"
                class="p-2 bg-gray-50 text-center text-xs text-gray-500"
              >
                + {{ reportData.orders.length - 10 }} transaksi lainnya
              </div>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="p-4 bg-gray-50 border-t border-gray-200 flex gap-3">
          <button
            @click="close"
            class="flex-1 px-4 py-2.5 border border-gray-200 rounded-lg text-gray-600 hover:bg-gray-100 transition text-sm"
          >
            Tutup
          </button>
          <button
            @click="exportExcel"
            :disabled="!reportData || reportData.orders?.length === 0"
            class="flex-1 px-4 py-2.5 bg-green-600 text-white rounded-lg hover:bg-green-700 transition flex items-center justify-center gap-2 disabled:bg-gray-300 text-sm"
          >
            <i class="fa-solid fa-file-excel"></i>
            Export Excel
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup>
import { ref } from "vue";
import { useToastStore } from "@/stores";
import { reportService } from "@/services";
import { formatCurrency, formatDate } from "@/utils/helpers";
import * as XLSX from "xlsx";

const toastStore = useToastStore();

const isOpen = ref(false);
const loading = ref(false);
const reportData = ref(null);

const today = new Date();
const firstDay = new Date(today.getFullYear(), today.getMonth(), 1);
const startDate = ref(firstDay.toISOString().split("T")[0]);
const endDate = ref(today.toISOString().split("T")[0]);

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

async function fetchReport() {
  loading.value = true;
  try {
    const response = await reportService.getSales(
      startDate.value,
      endDate.value,
    );
    reportData.value = response.data;
  } catch (err) {
    toastStore.error("Gagal memuat laporan: " + err.message);
  } finally {
    loading.value = false;
  }
}

function exportExcel() {
  if (!reportData.value?.orders?.length) return;

  // Prepare data for Excel
  const data = reportData.value.orders.map((order, index) => ({
    No: index + 1,
    "Invoice ID": order.invoice_id,
    Tanggal: formatDateTime(order.created_at),
    "Metode Pembayaran": order.payment_method,
    Status: order.status,
    Total: order.total_amount,
  }));

  // Add summary row
  data.push({});
  data.push({
    No: "",
    "Invoice ID": "TOTAL",
    Tanggal: "",
    "Metode Pembayaran": "",
    Status: "",
    Total: reportData.value.total_revenue || 0,
  });

  // Create workbook
  const wb = XLSX.utils.book_new();
  const ws = XLSX.utils.json_to_sheet(data);

  // Set column widths
  ws["!cols"] = [
    { wch: 5 },
    { wch: 20 },
    { wch: 25 },
    { wch: 20 },
    { wch: 10 },
    { wch: 15 },
  ];

  XLSX.utils.book_append_sheet(wb, ws, "Laporan Penjualan");

  // Download
  const filename = `Laporan_Penjualan_${startDate.value}_${endDate.value}.xlsx`;
  XLSX.writeFile(wb, filename);

  toastStore.success("Laporan berhasil di-export!");
}

function open() {
  isOpen.value = true;
  reportData.value = null;
}

function close() {
  isOpen.value = false;
}

defineExpose({ open });

if (typeof window !== "undefined") {
  window.openReportExportModal = open;
}
</script>
