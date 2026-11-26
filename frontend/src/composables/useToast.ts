import { ref } from "vue";

export interface ToastItem {
  id: number;
  message: string;
  type: "success" | "error";
}

const toasts = ref<ToastItem[]>([]);
const timers = new Map<number, ReturnType<typeof setTimeout>>();
let nextId = 1;

export function useToast() {
  const removeToast = (id: number) => {
    const timer = timers.get(id);
    if (timer) {
      clearTimeout(timer);
      timers.delete(id);
    }
    const index = toasts.value.findIndex((t) => t.id === id);
    if (index !== -1) {
      toasts.value.splice(index, 1);
    }
  };

  const showToast = (message: string, type: "success" | "error" = "success", duration = 3000) => {
    const id = nextId++;
    toasts.value.push({ id, message, type });
    const timer = setTimeout(() => {
      removeToast(id);
    }, duration);
    timers.set(id, timer);
  };

  return {
    list: toasts,
    show: showToast,
    success: (msg: string) => showToast(msg, "success"),
    error: (msg: string) => showToast(msg, "error"),
    removeToast,
  };
}
