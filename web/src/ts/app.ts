function showToast(message: string, duration = 2600): void {
  const container = document.getElementById("toast-container");
  if (!container) return;

  const toast = document.createElement("div");
  toast.className =
    "px-4 py-2.5 bg-[#0d0f28]/95 text-[#fcd67c] text-xs font-mono rounded-lg shadow-2xl border border-[#f5b847]/50 flex items-center gap-2 transition-all duration-300 transform translate-y-2 opacity-0";

  const dot = document.createElement("span");
  dot.className = "w-2 h-2 rounded-full bg-[#f5b847] shrink-0";
  dot.setAttribute("aria-hidden", "true");

  const label = document.createElement("span");
  label.textContent = message;

  toast.appendChild(dot);
  toast.appendChild(label);
  container.appendChild(toast);

  requestAnimationFrame(() => {
    toast.classList.remove("translate-y-2", "opacity-0");
    toast.classList.add("translate-y-0", "opacity-100");
  });

  window.setTimeout(() => {
    toast.classList.remove("translate-y-0", "opacity-100");
    toast.classList.add("translate-y-2", "opacity-0");
    window.setTimeout(() => toast.remove(), 300);
  }, duration);
}

function setupMobileNav(): void {
  const toggle = document.getElementById("mobile-nav-toggle") as HTMLButtonElement | null;
  const menu = document.getElementById("mobile-nav-menu");
  if (!toggle || !menu) return;

  const setOpen = (open: boolean) => {
    toggle.setAttribute("aria-expanded", open ? "true" : "false");
    menu.classList.toggle("hidden", !open);
  };

  toggle.addEventListener("click", () => {
    const isExpanded = toggle.getAttribute("aria-expanded") === "true";
    setOpen(!isExpanded);
  });

  menu.querySelectorAll("a").forEach((link) => {
    link.addEventListener("click", () => setOpen(false));
  });

  document.addEventListener("keydown", (evt) => {
    if (evt.key === "Escape") {
      setOpen(false);
    }
  });
}

function fallbackCopy(text: string): boolean {
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.setAttribute("readonly", "");
  textarea.style.position = "fixed";
  textarea.style.opacity = "0";
  document.body.appendChild(textarea);
  textarea.select();
  let ok = false;
  try {
    ok = document.execCommand("copy");
  } catch {
    ok = false;
  }
  textarea.remove();
  return ok;
}

function setupCopyButtons(): void {
  document.addEventListener("click", (evt) => {
    const target = evt.target as HTMLElement | null;
    const btn = target?.closest<HTMLButtonElement>("[data-copy]");
    if (!btn) return;

    const text = btn.getAttribute("data-copy");
    if (!text) return;

    if (navigator.clipboard && window.isSecureContext) {
      navigator.clipboard
        .writeText(text)
        .then(() => showToast(`Copied: ${text}`))
        .catch(() => {
          if (fallbackCopy(text)) {
            showToast(`Copied: ${text}`);
          } else {
            showToast("Clipboard permission denied");
          }
        });
      return;
    }

    if (fallbackCopy(text)) {
      showToast(`Copied: ${text}`);
    } else {
      showToast("Copy unavailable in this browser context");
    }
  });
}

function setupScrollReveal(): void {
  const targets = document.querySelectorAll<HTMLElement>(".reveal-init");
  if (targets.length === 0) return;

  const prefersReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (prefersReducedMotion || typeof IntersectionObserver === "undefined") {
    targets.forEach((el) => el.classList.add("is-revealed"));
    return;
  }

  const observer = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (!entry.isIntersecting) return;
        const el = entry.target as HTMLElement;
        el.classList.add("is-revealed");
        observer.unobserve(el);
      });
    },
    { threshold: 0.05, rootMargin: "0px 0px -24px 0px" }
  );

  targets.forEach((target) => observer.observe(target));
}

document.addEventListener("DOMContentLoaded", () => {
  setupMobileNav();
  setupCopyButtons();
  setupScrollReveal();
});
