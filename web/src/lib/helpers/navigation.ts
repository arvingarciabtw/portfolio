import { goto } from "$app/navigation";
import { global as G, pageMaps } from "#lib/stores/global.svelte.js";

function isVisible(el: HTMLElement): boolean {
  const check = (el as HTMLElement & { checkVisibility?: () => boolean })
    .checkVisibility;

  return check ? check.call(el) : el.getClientRects().length > 0;
}

function visibleNavigables(): HTMLAnchorElement[] {
  return Array.from(
    document.querySelectorAll<HTMLAnchorElement>("[data-navigable]"),
  ).filter(isVisible);
}

function getNavigable(row: number, idx: number): HTMLAnchorElement | null {
  return (
    visibleNavigables().find(
      (el) =>
        Number(el.dataset.row) === row && Number(el.dataset.idx) === idx,
    ) ?? null
  );
}

function resetForRoute(path: string) {
  G.activeRow = 1;
  G.activeIndex = 0;

  switch (path) {
    case "/":
      pageMaps.home[0] = 0;
      G.activeIndex = pageMaps.home[1];
      break;
    case "/about":
      pageMaps.about[0] = 3;
      G.activeIndex = pageMaps.about[1];
      break;
  }
}

export function navigate(path: string) {
  if (!path.startsWith("/")) return;

  goto(path);
  resetForRoute(path);
}

export function render(e: KeyboardEvent): {
  external: boolean;
  path: string;
} {
  e.preventDefault();

  const navigable = getNavigable(G.activeRow, G.activeIndex);

  if (!navigable) {
    return {
      external: false,
      path: "",
    };
  }

  navigable.click();

  const target = new URL(navigable.href);
  const isCurrentRoute = target.origin === globalThis.location.origin &&
    target.pathname === globalThis.location.pathname;

  if (isCurrentRoute) {
    return {
      external: false,
      path: "",
    };
  }

  return {
    external: navigable.target === "_blank",
    path: target.pathname,
  };
}

export const move = {
  left: (e: KeyboardEvent) => {
    e.preventDefault();

    if (G.activeRow === 0) {
      if (G.activeIndex > 0) {
        G.activeIndex--;
        render(e);
      }
      return;
    }

    if (G.activeIndex > 0) {
      G.activeIndex--;
    }
  },
  down: (e: KeyboardEvent) => {
    e.preventDefault();

    if (G.activeRow < G.maxRow) {
      if (G.maxRowIndex > 0) {
        G.indexMap[G.activeRow] = G.activeIndex;
      }
      G.activeRow++;
      G.activeIndex = G.indexMap[G.activeRow] ?? 0;
    }
  },
  up: (e: KeyboardEvent) => {
    e.preventDefault();

    if (G.activeRow > 0) {
      if (G.maxRowIndex > 0) {
        G.indexMap[G.activeRow] = G.activeIndex;
      }
      G.activeRow--;
      G.activeIndex = G.indexMap[G.activeRow] ?? 0;
    }
  },
  right: (e: KeyboardEvent) => {
    e.preventDefault();

    if (G.activeRow === 0) {
      if (G.activeIndex < G.maxRowIndex) {
        G.activeIndex++;
        render(e);
      }
      return;
    }

    if (G.activeIndex < G.maxRowIndex) {
      G.activeIndex++;
    }
  },
};

export function execute(e: KeyboardEvent) {
  const inHeader = G.activeRow === 0;
  const { external, path } = render(e);

  if (!inHeader && !external && path) {
    resetForRoute(path);
  }
}
