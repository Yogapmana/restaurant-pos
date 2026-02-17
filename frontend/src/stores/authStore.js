import { defineStore } from "pinia";
import { ref, computed } from "vue";
import api from "@/services/api";

export const useAuthStore = defineStore("auth", () => {
  const token = ref(localStorage.getItem("token") || "");
  const user = ref(JSON.parse(localStorage.getItem("user") || "null"));
  const loading = ref(false);
  const error = ref(null);

  // Computed
  const isAuthenticated = computed(() => !!token.value);
  const isAdmin = computed(() => user.value?.role === "ADMIN");
  const isKasir = computed(() => user.value?.role === "KASIR");
  const userName = computed(() => user.value?.name || "Guest");

  // Set auth header on init
  if (token.value) {
    api.defaults.headers.common["Authorization"] = `Bearer ${token.value}`;
  }

  // Actions
  async function login(username, password) {
    loading.value = true;
    error.value = null;

    try {
      const response = await api.post("/auth/login", { username, password });
      const { token: newToken, user: userData } = response.data;

      // Save to state
      token.value = newToken;
      user.value = userData;

      // Save to localStorage
      localStorage.setItem("token", newToken);
      localStorage.setItem("user", JSON.stringify(userData));

      // Set auth header
      api.defaults.headers.common["Authorization"] = `Bearer ${newToken}`;

      return true;
    } catch (err) {
      error.value = err.message || "Login gagal";
      throw err;
    } finally {
      loading.value = false;
    }
  }

  function logout() {
    // Clear state
    token.value = "";
    user.value = null;

    // Clear localStorage
    localStorage.removeItem("token");
    localStorage.removeItem("user");

    // Clear auth header
    delete api.defaults.headers.common["Authorization"];
  }

  async function fetchCurrentUser() {
    if (!token.value) return null;

    try {
      const response = await api.get("/auth/me");
      user.value = response.data;
      localStorage.setItem("user", JSON.stringify(response.data));
      return response.data;
    } catch (err) {
      // Token invalid, logout
      logout();
      return null;
    }
  }

  return {
    token,
    user,
    loading,
    error,
    isAuthenticated,
    isAdmin,
    isKasir,
    userName,
    login,
    logout,
    fetchCurrentUser,
  };
});
