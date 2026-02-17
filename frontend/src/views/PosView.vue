<template>
  <div class="flex flex-col lg:flex-row w-full h-full min-h-0 bg-slate-100 relative">
    <!-- LEFT: Product Section -->
    <section class="flex-1 flex flex-col min-h-0 overflow-hidden relative z-0">
      <!-- Search Bar -->
      <div class="p-4 bg-white border-b border-gray-200 shadow-sm z-10">
        <div class="relative w-full max-w-lg mx-auto lg:mx-0">
          <i
            class="fa-solid fa-search absolute left-4 top-1/2 -translate-y-1/2 text-gray-400"
          ></i>
          <input
            ref="searchInput"
            v-model="searchQuery"
            type="text"
            placeholder="Cari menu favorit..."
            class="w-full pl-11 pr-4 py-3 bg-gray-50 border border-gray-200 rounded-xl text-sm focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500 focus:bg-white outline-none transition-all"
          />
        </div>
      </div>

      <!-- Category Tabs -->
      <div class="px-4 py-3 bg-white border-b border-gray-200 flex gap-2 overflow-x-auto no-scrollbar">
        <button
          @click="selectedCategory = null"
          :class="[
            'px-4 py-2 rounded-xl text-sm font-semibold transition-all whitespace-nowrap',
            !selectedCategory
              ? 'bg-primary-600 text-white shadow-md shadow-primary-500/30'
              : 'bg-gray-50 text-gray-600 hover:bg-gray-100 border border-gray-100',
          ]"
        >
          Semua
        </button>
        <button
          v-for="cat in categories"
          :key="cat.id"
          @click="selectedCategory = cat.id"
          :class="[
            'px-4 py-2 rounded-xl text-sm font-semibold transition-all whitespace-nowrap',
            selectedCategory === cat.id
              ? 'bg-primary-600 text-white shadow-md shadow-primary-500/30'
              : 'bg-gray-50 text-gray-600 hover:bg-gray-100 border border-gray-100',
          ]"
        >
          {{ cat.name }}
        </button>
      </div>

      <!-- Products Grid -->
      <div class="flex-1 overflow-y-auto p-4 lg:p-6 scroll-smooth">
        <div
          v-if="filteredProducts.length === 0"
          class="h-full flex flex-col items-center justify-center text-gray-400 animate-fade-in"
        >
          <div class="w-20 h-20 bg-gray-100 rounded-full flex items-center justify-center mb-4">
            <i class="fa-solid fa-mug-hot text-4xl text-gray-300"></i>
          </div>
          <p class="font-medium">Menu tidak ditemukan</p>
        </div>

        <div
          class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-3 xl:grid-cols-4 2xl:grid-cols-5 gap-4 pb-20 lg:pb-0"
        >
          <div
            v-for="product in filteredProducts"
            :key="product.id"
            @click="addToCart(product)"
            :class="[
              'bg-white rounded-2xl p-3 cursor-pointer hover:shadow-lg hover:-translate-y-1 transition-all border border-gray-100 relative group',
              product.stock === 0 ? 'opacity-60 grayscale cursor-not-allowed' : '',
            ]"
          >
            <!-- Product Icon -->
            <div
              class="w-full aspect-square bg-gray-50 rounded-xl flex items-center justify-center mb-3 relative overflow-hidden"
            >
              <i
                :class="[
                  getCategoryIcon(getCategoryName(product.category_id)),
                  'text-3xl sm:text-4xl text-gray-300 group-hover:scale-110 transition-transform duration-300',
                ]"
              ></i>
              
              <!-- Hover Overlay -->
              <div v-if="product.stock > 0" class="absolute inset-0 bg-primary-900/10 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center">
                 <div class="w-10 h-10 bg-white rounded-full flex items-center justify-center shadow-lg transform scale-0 group-hover:scale-100 transition-transform duration-300">
                    <i class="fa-solid fa-plus text-primary-600"></i>
                 </div>
              </div>
            </div>

            <!-- Stock Badge -->
            <span
              v-if="product.stock === 0"
              class="absolute top-3 right-3 bg-red-500/90 backdrop-blur text-white text-[10px] px-2 py-1 rounded-lg font-bold shadow-sm"
            >
              Habis
            </span>
            <span
              v-else-if="product.stock <= 5"
              class="absolute top-3 right-3 bg-orange-500/90 backdrop-blur text-white text-[10px] px-2 py-1 rounded-lg font-bold shadow-sm"
            >
              Sisa {{ product.stock }}
            </span>

            <!-- Product Info -->
            <div class="space-y-1">
              <p class="text-[10px] font-bold text-primary-600 uppercase tracking-wider bg-primary-50 inline-block px-1.5 rounded">
                {{ getCategoryName(product.category_id) }}
              </p>
              <h3
                class="font-bold text-gray-800 text-sm leading-tight line-clamp-2 min-h-[2.5em]"
              >
                {{ product.name }}
              </h3>
              <div class="flex items-center justify-between pt-1">
                <span class="font-extrabold text-gray-900 text-base">
                  {{ formatCurrency(product.price) }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Mobile Cart Toggle (Floating) -->
    <button
      @click="showMobileCart = !showMobileCart"
      class="lg:hidden fixed bottom-6 right-6 z-50 w-16 h-16 bg-primary-600 text-white rounded-full shadow-lg shadow-primary-600/40 flex items-center justify-center transition-transform active:scale-95"
    >
      <div class="relative">
        <i class="fa-solid fa-basket-shopping text-2xl"></i>
        <span
          v-if="items.length > 0"
          class="absolute -top-2 -right-2 bg-red-500 text-white text-xs font-bold w-5 h-5 flex items-center justify-center rounded-full border-2 border-primary-600"
        >
          {{ totalItems }}
        </span>
      </div>
    </button>

    <!-- Mobile Cart Overlay -->
    <div 
      v-if="showMobileCart" 
      class="fixed inset-0 bg-black/50 z-40 lg:hidden backdrop-blur-sm transition-opacity"
      @click="showMobileCart = false"
    ></div>

    <!-- RIGHT: Cart Sidebar -->
    <aside
      :class="[
        'fixed lg:static inset-y-0 right-0 z-50 w-80 sm:w-96 lg:w-96 bg-white border-l border-gray-200 flex flex-col shadow-2xl lg:shadow-none transition-transform duration-300 ease-in-out transform',
        showMobileCart ? 'translate-x-0' : 'translate-x-full lg:translate-x-0'
      ]"
    >
      <!-- Cart Header -->
      <div class="p-5 border-b border-gray-100 flex items-center justify-between bg-white">
        <div>
          <h2 class="font-bold text-gray-800 text-xl">Pesanan</h2>
          <p class="text-sm text-gray-400 font-medium">{{ items.length > 0 ? `${totalItems} item dipilih` : 'Belum ada pesanan' }}</p>
        </div>
        <button 
          @click="showMobileCart = false"
          class="lg:hidden w-8 h-8 flex items-center justify-center bg-gray-100 rounded-full text-gray-500"
        >
          <i class="fa-solid fa-times"></i>
        </button>
      </div>

      <!-- Cart Items -->
      <div class="flex-1 overflow-y-auto bg-gray-50/30">
        <!-- Empty State -->
        <div
          v-if="items.length === 0"
          class="h-full flex flex-col items-center justify-center text-gray-400 p-8 text-center"
        >
          <div class="w-24 h-24 bg-gray-100 rounded-full flex items-center justify-center mb-4 animate-bounce-short">
            <i class="fa-solid fa-basket-shopping text-4xl text-gray-300"></i>
          </div>
          <h3 class="font-bold text-gray-600 text-lg">Keranjang Kosong</h3>
          <p class="text-sm mt-1">Pilih menu di samping untuk mulai memesan</p>
        </div>

        <!-- Items List -->
        <div v-else class="p-3 space-y-3">
          <div
            v-for="item in items"
            :key="item.product_id"
            class="p-3 bg-white rounded-xl border border-gray-100 shadow-sm flex gap-3 transition-all hover:border-primary-100"
          >
            <div class="flex-1">
              <p class="font-bold text-gray-800 text-sm line-clamp-1">{{ item.name }}</p>
              <p class="text-primary-600 font-bold text-sm mt-0.5">
                {{ formatCurrency(item.price) }}
              </p>
            </div>
            <div class="flex items-center gap-3 bg-gray-50 rounded-lg p-1">
              <button
                @click="updateQty(item.product_id, -1)"
                class="w-7 h-7 rounded-md bg-white border border-gray-200 hover:border-primary-300 text-gray-500 hover:text-primary-600 flex items-center justify-center transition shadow-sm"
              >
                <i class="fa-solid fa-minus text-xs"></i>
              </button>
              <span class="w-6 text-center font-bold text-sm text-gray-700">{{
                item.quantity
              }}</span>
              <button
                @click="updateQty(item.product_id, 1)"
                class="w-7 h-7 rounded-md bg-primary-600 hover:bg-primary-700 text-white border border-transparent flex items-center justify-center transition shadow-sm shadow-primary-200"
              >
                <i class="fa-solid fa-plus text-xs"></i>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Cart Footer -->
      <div class="p-5 border-t border-gray-200 bg-white shadow-[0_-4px_6px_-1px_rgba(0,0,0,0.05)] z-10">
        <div class="space-y-3 mb-5">
          <div class="flex justify-between text-sm">
            <span class="text-gray-500 font-medium">Subtotal</span>
            <span class="font-bold text-gray-700">{{ formatCurrency(subtotal) }}</span>
          </div>
          <div class="flex justify-between text-sm">
            <span class="text-gray-500 font-medium">Pajak 10%</span>
            <span class="font-bold text-gray-700">{{ formatCurrency(tax) }}</span>
          </div>
          <div class="w-full h-px bg-dashed border-t border-dashed border-gray-300 my-2"></div>
          <div
            class="flex justify-between text-xl font-extrabold"
          >
            <span class="text-gray-800">Total</span>
            <span class="text-primary-600">{{ formatCurrency(total) }}</span>
          </div>
        </div>

        <button
          @click="openPayment"
          :disabled="items.length === 0"
          class="w-full bg-gradient-to-r from-primary-600 to-primary-500 hover:from-primary-700 hover:to-primary-600 disabled:from-gray-300 disabled:to-gray-400 disabled:cursor-not-allowed text-white py-3.5 rounded-xl font-bold shadow-lg shadow-primary-500/30 hover:shadow-primary-500/50 transition-all transform active:scale-95 flex items-center justify-center gap-2 group"
        >
          <span>Bayar Sekarang</span>
          <i class="fa-solid fa-arrow-right group-hover:translate-x-1 transition-transform"></i>
        </button>
      </div>
    </aside>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from "vue";
import { storeToRefs } from "pinia";
import { useProductStore, useCartStore, useToastStore } from "@/stores";
import { formatCurrency, getCategoryIcon } from "@/utils/helpers";

const productStore = useProductStore();
const cartStore = useCartStore();
const toastStore = useToastStore();

const { products, categories } = storeToRefs(productStore);
const { items, totalItems, subtotal, tax, total } = storeToRefs(cartStore);

const searchQuery = ref("");
const selectedCategory = ref(null);
const searchInput = ref(null);
const showMobileCart = ref(false); // State for mobile cart

function getCategoryName(categoryId) {
  const cat = categories.value.find((c) => c.id === categoryId);
  return cat?.name || "Lainnya";
}

const filteredProducts = computed(() => {
  return products.value.filter((p) => {
    const matchCategory =
      !selectedCategory.value || p.category_id === selectedCategory.value;
    const matchSearch = p.name
      .toLowerCase()
      .includes(searchQuery.value.toLowerCase());
    return matchCategory && matchSearch;
  });
});

function addToCart(product) {
  if (product.stock === 0) return;
  try {
    cartStore.addItem(product);
    // Optional: open cart on mobile when adding item
    // showMobileCart.value = true; 
  } catch (err) {
    toastStore.error(err.message);
  }
}

function updateQty(productId, change) {
  try {
    cartStore.updateQuantity(productId, change);
  } catch (err) {
    toastStore.error(err.message);
  }
}

function openPayment() {
  if (window.openPaymentModal) {
    window.openPaymentModal();
    showMobileCart.value = false;
  }
}

function handleKeydown(e) {
  if (e.key === "/") {
    e.preventDefault();
    searchInput.value?.focus();
  }
  if (e.key === "Escape" && showMobileCart.value) {
    showMobileCart.value = false;
  }
}

onMounted(() => {
  window.addEventListener("keydown", handleKeydown);
});

onUnmounted(() => {
  window.removeEventListener("keydown", handleKeydown);
});
</script>
