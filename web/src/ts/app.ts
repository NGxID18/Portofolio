const KNOWN_COMMANDS = [
  "help",
  "fastfetch",
  "neofetch",
  "whoami",
  "uname -a",
  "uptime",
  "projects",
  "writeups",
  "skills",
  "contact",
  "clear",
];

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
        .then(() => showToast(`Copied to clipboard: ${text}`))
        .catch(() => {
          if (fallbackCopy(text)) {
            showToast(`Copied to clipboard: ${text}`);
          } else {
            showToast("Clipboard permission denied");
          }
        });
      return;
    }

    if (fallbackCopy(text)) {
      showToast(`Copied to clipboard: ${text}`);
    } else {
      showToast("Copy unavailable in this browser context");
    }
  });
}

function syncMemoryBars(): void {
  const bars = document.querySelectorAll<HTMLElement>("[data-mem-bar]");
  bars.forEach((bar) => {
    const raw = bar.getAttribute("data-percent");
    if (!raw) return;
    const parsed = Number.parseInt(raw, 10);
    if (Number.isNaN(parsed)) return;
    const clamped = Math.min(Math.max(parsed, 0), 100);
    bar.style.width = `${clamped}%`;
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

function setupTerminalCLI(): void {
  const form = document.getElementById("cli-form") as HTMLFormElement | null;
  const input = document.getElementById("terminal-input") as HTMLInputElement | null;
  const output = document.getElementById("terminal-cli-output");
  if (!form || !input || !output) return;

  const history: string[] = [];
  let historyIdx = -1;

  const clearOutput = () => {
    const notice = document.createElement("div");
    notice.className = "text-slate-500 italic";
    notice.textContent = "Terminal buffer cleared. Type 'help' to list commands.";
    output.replaceChildren(notice);
    input.value = "";
  };

  form.addEventListener("htmx:beforeRequest", (evt: Event) => {
    const cmd = input.value.trim();
    if (!cmd) {
      evt.preventDefault();
      return;
    }
    if (cmd.toLowerCase() === "clear") {
      evt.preventDefault();
      clearOutput();
      return;
    }
    if (history[history.length - 1] !== cmd) {
      history.push(cmd);
    }
    historyIdx = history.length;
  });

  form.addEventListener("htmx:afterRequest", () => {
    input.value = "";
    output.scrollTop = output.scrollHeight;
  });

  form.addEventListener("htmx:responseError", () => {
    const row = document.createElement("div");
    row.className = "text-rose-400 text-xs font-mono";
    row.textContent = "Failed to communicate with host daemon (or rate limit exceeded).";
    output.appendChild(row);
    output.scrollTop = output.scrollHeight;
  });

  input.addEventListener("keydown", (evt) => {
    if (evt.key === "ArrowUp") {
      if (history.length === 0) return;
      evt.preventDefault();
      historyIdx = Math.max(0, historyIdx - 1);
      input.value = history[historyIdx] ?? "";
    } else if (evt.key === "ArrowDown") {
      if (history.length === 0) return;
      evt.preventDefault();
      historyIdx = Math.min(history.length, historyIdx + 1);
      input.value = historyIdx === history.length ? "" : (history[historyIdx] ?? "");
    } else if (evt.key === "Tab") {
      const partial = input.value.trim().toLowerCase();
      if (!partial) return;
      const match = KNOWN_COMMANDS.find((c) => c.startsWith(partial));
      if (match) {
        evt.preventDefault();
        input.value = match;
      }
    }
  });

  document.querySelectorAll<HTMLButtonElement>("[data-cli-cmd]").forEach((chip) => {
    chip.addEventListener("click", () => {
      const cmd = chip.getAttribute("data-cli-cmd");
      if (!cmd) return;
      if (cmd === "clear") {
        clearOutput();
        input.focus();
        return;
      }
      input.value = cmd;
      form.requestSubmit();
      input.focus();
    });
  });

  output.addEventListener("click", () => {
    const selection = window.getSelection();
    if (!selection || selection.toString().length === 0) {
      input.focus();
    }
  });
}

document.addEventListener("DOMContentLoaded", () => {
  setupMobileNav();
  setupCopyButtons();
  syncMemoryBars();
  setupScrollReveal();
  setupTerminalCLI();
  document.body.addEventListener("htmx:afterSwap", syncMemoryBars);
});
