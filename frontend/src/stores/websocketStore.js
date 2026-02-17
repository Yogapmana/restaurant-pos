import { defineStore } from "pinia";
import { ref, computed } from "vue";
import { useAuthStore } from "./authStore";

export const useWebSocketStore = defineStore("websocket", () => {
  const ws = ref(null);
  const connected = ref(false);
  const reconnectAttempts = ref(0);
  const maxReconnectAttempts = 5;
  const reconnectDelay = ref(1000); // Start with 1 second

  const authStore = useAuthStore();

  // Event listeners
  const listeners = ref({});

  function connect() {
    if (!authStore.isAuthenticated) {
      console.log("Not authenticated, skipping WebSocket connection");
      return;
    }

    if (ws.value && ws.value.readyState === WebSocket.OPEN) {
      console.log("WebSocket already connected");
      return;
    }

    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const wsUrl = `${protocol}//${window.location.host}/ws`;

    console.log("Connecting to WebSocket:", wsUrl);

    try {
      ws.value = new WebSocket(wsUrl);

      ws.value.onopen = () => {
        console.log("WebSocket connected");
        connected.value = true;
        reconnectAttempts.value = 0;
        reconnectDelay.value = 1000;
      };

      ws.value.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data);
          console.log("WebSocket message received:", message);

          // Emit to listeners
          if (message.type && listeners.value[message.type]) {
            listeners.value[message.type].forEach((callback) => {
              callback(message.data);
            });
          }
        } catch (err) {
          console.error("Error parsing WebSocket message:", err);
        }
      };

      ws.value.onerror = (error) => {
        console.error("WebSocket error:", error);
      };

      ws.value.onclose = () => {
        console.log("WebSocket disconnected");
        connected.value = false;
        ws.value = null;

        // Attempt to reconnect with exponential backoff
        if (
          authStore.isAuthenticated &&
          reconnectAttempts.value < maxReconnectAttempts
        ) {
          reconnectAttempts.value++;
          console.log(
            `Reconnecting in ${reconnectDelay.value}ms (attempt ${reconnectAttempts.value}/${maxReconnectAttempts})`,
          );

          setTimeout(() => {
            connect();
          }, reconnectDelay.value);

          // Exponential backoff
          reconnectDelay.value = Math.min(reconnectDelay.value * 2, 30000);
        }
      };
    } catch (err) {
      console.error("Error creating WebSocket:", err);
    }
  }

  function disconnect() {
    if (ws.value) {
      ws.value.close();
      ws.value = null;
      connected.value = false;
    }
  }

  function on(eventType, callback) {
    if (!listeners.value[eventType]) {
      listeners.value[eventType] = [];
    }
    listeners.value[eventType].push(callback);
  }

  function off(eventType, callback) {
    if (listeners.value[eventType]) {
      listeners.value[eventType] = listeners.value[eventType].filter(
        (cb) => cb !== callback,
      );
    }
  }

  return {
    connected,
    connect,
    disconnect,
    on,
    off,
  };
});
