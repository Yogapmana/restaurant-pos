<template>
  <Transition name="fade">
    <div
      v-if="isOpen"
      class="fixed inset-0 bg-gray-900/60 backdrop-blur-sm z-50 flex items-center justify-center p-4"
      @click.self="close"
    >
      <div
        class="bg-white rounded-2xl shadow-2xl max-w-lg w-full transform transition-all overflow-hidden"
      >
        <!-- Header -->
        <div
          class="p-6 border-b border-gray-100 flex justify-between items-center bg-gray-50"
        >
          <h3 class="text-lg font-bold text-gray-800">
            {{ isEdit ? "Edit Produk" : "Tambah Produk Baru" }}
          </h3>
          <button
            @click="close"
            class="text-gray-400 hover:text-gray-600 w-8 h-8 flex items-center justify-center rounded-full hover:bg-gray-200 transition"
          >
            <i class="fa-solid fa-times"></i>
          </button>
        </div>

        <!-- Form -->
        <form @submit.prevent="handleSubmit" class="p-6 space-y-4">
          <!-- Name -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Nama Produk <span class="text-red-500">*</span>
            </label>
            <input
              v-model="form.name"
              type="text"
              class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:ring-2 focus:ring-teal-500 focus:border-transparent"
              placeholder="Contoh: Nasi Goreng Spesial"
              required
            />
          </div>

          <!-- Category -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Kategori <span class="text-red-500">*</span>
            </label>
            <select
              v-model="form.category_id"
              class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:ring-2 focus:ring-teal-500 focus:border-transparent"
              required
            >
              <option value="">Pilih Kategori</option>
              <option v-for="cat in categories" :key="cat.id" :value="cat.id">
                {{ cat.name }}
              </option>
            </select>
          </div>

          <!-- Price & Stock -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Harga (Rp) <span class="text-red-500">*</span>
              </label>
              <input
                v-model.number="form.price"
                type="number"
                min="0"
                class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:ring-2 focus:ring-teal-500 focus:border-transparent"
                placeholder="35000"
                required
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Stok <span class="text-red-500">*</span>
              </label>
              <input
                v-model.number="form.stock"
                type="number"
                min="0"
                class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:ring-2 focus:ring-teal-500 focus:border-transparent"
                placeholder="100"
                required
              />
            </div>
          </div>

          <!-- Image URL (optional) -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              URL Gambar (Opsional)
            </label>
            <input
              v-model="form.image_url"
              type="url"
              class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:ring-2 focus:ring-teal-500 focus:border-transparent"
              placeholder="https://example.com/image.jpg"
            />
          </div>

          <!-- Error Message -->
          <div
            v-if="error"
            class="p-3 bg-red-50 border border-red-200 rounded-lg text-red-600 text-sm"
          >
            {{ error }}
          </div>

          <!-- Buttons -->
          <div class="flex gap-3 pt-2">
            <button
              type="button"
              @click="close"
              class="flex-1 px-4 py-3 border border-gray-200 rounded-xl text-gray-600 hover:bg-gray-100 transition font-medium"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="loading"
              class="flex-1 px-4 py-3 bg-teal-600 text-white rounded-xl hover:bg-teal-700 transition font-medium flex items-center justify-center gap-2"
            >
              <i v-if="loading" class="fa-solid fa-spinner animate-spin"></i>
              {{ isEdit ? "Simpan Perubahan" : "Tambah Produk" }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </Transition>
</template>

<script setup>
import { ref, reactive, computed } from "vue";
import { storeToRefs } from "pinia";
import { useProductStore, useToastStore } from "@/stores";
import { productService } from "@/services";

const productStore = useProductStore();
const toastStore = useToastStore();
const { categories } = storeToRefs(productStore);

const isOpen = ref(false);
const isEdit = ref(false);
const loading = ref(false);
const error = ref("");
const editingId = ref(null);

const form = reactive({
  name: "",
  category_id: "",
  price: 0,
  stock: 0,
  image_url: "",
});

function resetForm() {
  form.name = "";
  form.category_id = "";
  form.price = 0;
  form.stock = 0;
  form.image_url = "";
  error.value = "";
  editingId.value = null;
}

function open(product = null) {
  resetForm();
  isOpen.value = true;

  if (product) {
    isEdit.value = true;
    editingId.value = product.id;
    form.name = product.name;
    form.category_id = product.category_id;
    form.price = product.price;
    form.stock = product.stock;
    form.image_url = product.image_url || "";
  } else {
    isEdit.value = false;
  }
}

function close() {
  isOpen.value = false;
  resetForm();
}

async function handleSubmit() {
  loading.value = true;
  error.value = "";

  try {
    const data = {
      name: form.name,
      category_id: parseInt(form.category_id),
      price: form.price,
      stock: form.stock,
      image_url: form.image_url || "",
    };

    if (isEdit.value) {
      await productService.update(editingId.value, data);
      toastStore.success("Produk berhasil diperbarui");
    } else {
      await productService.create(data);
      toastStore.success("Produk berhasil ditambahkan");
    }

    // Refresh products
    await productStore.fetchProducts();
    close();
  } catch (err) {
    error.value = err.message || "Gagal menyimpan produk";
  } finally {
    loading.value = false;
  }
}

defineExpose({ open });

// Global access
if (typeof window !== "undefined") {
  window.openProductFormModal = open;
}
</script>
