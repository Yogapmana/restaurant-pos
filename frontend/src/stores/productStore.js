import { defineStore } from "pinia";
import { ref, computed } from "vue";
import { productService, categoryService } from "@/services";

export const useProductStore = defineStore("product", () => {
  const products = ref([]);
  const categories = ref([]);
  const loading = ref(false);
  const error = ref(null);

  // Computed
  const lowStockProducts = computed(() =>
    products.value.filter((p) => p.stock <= 10)
  );

  const productsByCategory = computed(
    () => (categoryId) =>
      products.value.filter((p) => p.category_id === categoryId)
  );

  // Actions
  async function fetchProducts() {
    loading.value = true;
    error.value = null;
    try {
      const response = await productService.getAll();
      products.value = response.data || [];
    } catch (err) {
      error.value = err.message;
    } finally {
      loading.value = false;
    }
  }

  async function fetchCategories() {
    try {
      const response = await categoryService.getAll();
      categories.value = response.data || [];
    } catch (err) {
      error.value = err.message;
    }
  }

  async function addStock(productId, amount) {
    try {
      await productService.addStock(productId, amount);
      await fetchProducts();
    } catch (err) {
      error.value = err.message;
      throw err;
    }
  }

  async function updateStock(productId, stock) {
    try {
      await productService.updateStock(productId, stock);
      await fetchProducts();
    } catch (err) {
      error.value = err.message;
      throw err;
    }
  }

  function getProductById(id) {
    return products.value.find((p) => p.id === id);
  }

  return {
    products,
    categories,
    loading,
    error,
    lowStockProducts,
    productsByCategory,
    fetchProducts,
    fetchCategories,
    addStock,
    updateStock,
    getProductById,
  };
});
