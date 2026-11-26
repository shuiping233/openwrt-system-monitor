import { ref, readonly } from "vue";
import { useSettings } from "./useSettings";

type LifecycleCallback = () => void;

const isStopped = ref(false);
const isInBackground = ref(false);

const stopListeners = new Set<LifecycleCallback>();
const resumeListeners = new Set<LifecycleCallback>();

let backgroundTimer: ReturnType<typeof setTimeout> | null = null;
let initialized = false;

function clearBackgroundTimer() {
  if (backgroundTimer !== null) {
    clearTimeout(backgroundTimer);
    backgroundTimer = null;
  }
}

function triggerStop() {
  if (isStopped.value) return;
  isStopped.value = true;
  for (const cb of stopListeners) cb();
}

function triggerResume() {
  if (!isStopped.value) return;
  isStopped.value = false;
  for (const cb of resumeListeners) cb();
}

function ensureGlobalListeners() {
  if (initialized || typeof document === "undefined") return;
  initialized = true;

  const { settings } = useSettings();

  document.addEventListener("visibilitychange", () => {
    if (document.hidden) {
      isInBackground.value = true;
      if (!settings.enable_background_stop) return;
      clearBackgroundTimer();
      backgroundTimer = setTimeout(triggerStop, settings.background_stop_delay * 1000);
    } else {
      isInBackground.value = false;
      clearBackgroundTimer();
      triggerResume();
    }
  });

  if (typeof window !== "undefined" && "onfreeze" in window) {
    window.addEventListener("freeze", () => {
      isInBackground.value = true;
      if (settings.enable_background_stop) {
        clearBackgroundTimer();
        triggerStop();
      }
    });
  }
}

export function useBackgroundStop() {
  ensureGlobalListeners();

  const registerCallbacks = (
    onStop: LifecycleCallback,
    onResume: LifecycleCallback,
  ): (() => void) => {
    stopListeners.add(onStop);
    resumeListeners.add(onResume);
    return () => {
      stopListeners.delete(onStop);
      resumeListeners.delete(onResume);
    };
  };

  return {
    isStopped: readonly(isStopped),
    isInBackground: readonly(isInBackground),
    registerCallbacks,
    stop: triggerStop,
    resume: triggerResume,
  };
}
