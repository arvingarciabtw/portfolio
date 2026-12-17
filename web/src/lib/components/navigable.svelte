<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { global as G, pageMaps } from "#lib/stores/global.svelte.js";
  import { navigate } from "#lib/helpers/navigation.js";

  let shake = $state({
    left: false,
    down: false,
    up: false,
    right: false,
  });

  let {
    content,
    href,
    external,
    row,
    idx,
    underlined = false,
    multi = false,
    ...rest
  } = $props();

  const isActive = $derived(row == G.activeRow && idx == G.activeIndex);
  const isBlog = $derived(page.url.pathname.startsWith("/blog/"));
  const showLastVisited = $derived(
    !isBlog && multi && G.indexMap[row] === idx && row != G.activeRow,
  );

  function setPageMap() {
    switch (page.url.pathname) {
      case "/":
        pageMaps.home[G.activeRow] = G.activeIndex;
        break;
      case "/about":
        pageMaps.about[G.activeRow] = G.activeIndex;
        break;
    }
  }

  function navigationListener(e: KeyboardEvent) {
    if (!isActive) return;

    const rowMatches = row == G.activeRow;
    const idxMatches = idx == G.activeIndex;
    const inFirstRow = G.activeRow == 0;
    const inLastRow = G.activeRow == G.maxRow;
    const inFirstIdx = idx == 0;
    const inLastIdx = idx == G.maxRowIndex;

    switch (e.key) {
      case "h":
      case "ArrowLeft":
        if (inFirstIdx && rowMatches && idxMatches) shake.left = true;
        setPageMap();
        break;
      case "j":
      case "ArrowDown":
        if (rowMatches && idxMatches && inLastRow) shake.down = true;
        setPageMap();
        break;
      case "k":
      case "ArrowUp":
        if (rowMatches && idxMatches && inFirstRow) shake.up = true;
        setPageMap();
        break;
      case "l":
      case "ArrowRight":
        if (inLastIdx && rowMatches && idxMatches) shake.right = true;
        setPageMap();
        break;
    }
  }

  onMount(() => {
    window.addEventListener("keydown", navigationListener);

    return () => {
      window.removeEventListener("keydown", navigationListener);
    };
  });

  let el: any;
  $effect(() => {
    if (!isActive) return;

    if (isBlog) {
      const toc = el.closest("[data-toc]") as HTMLElement | null;
      if (!toc) return;

      const itemRect = el.getBoundingClientRect();
      const tocRect = toc.getBoundingClientRect();

      if (itemRect.top < tocRect.top) {
        toc.scrollTop -= tocRect.top - itemRect.top;
      } else if (itemRect.bottom > tocRect.bottom) {
        toc.scrollTop += itemRect.bottom - tocRect.bottom;
      }
      return;
    }

    el.scrollIntoView({ behavior: "smooth", block: "nearest" });
  });
</script>

<a
  bind:this={el}
  class={`navigable 
    ${showLastVisited && "last-visited"} 
    ${isActive && "active"} 
    ${underlined && "underlined"} 
    ${shake.left && "shake-left"} 
    ${shake.down && "shake-down"} 
    ${shake.up && "shake-up"}
    ${shake.right && "shake-right"}`}
  {href}
  target={external ? "_blank" : undefined}
  rel={external ? "noopener noreferrer" : undefined}
  data-navigable
  data-row={row}
  data-idx={idx}
  onmousedown={() => {
    G.activeRow = row;
    G.activeIndex = idx;
    navigate(href);
  }}
  onanimationend={() => {
    shake.left = false;
    shake.down = false;
    shake.up = false;
    shake.right = false;
  }}
  {...rest}
>
  {content}
</a>

<style>
  a.navigable {
    padding: 1px 0.25rem;
    max-width: 100%;
    display: inline-block;
    color: inherit;
    line-height: 1.5;
    scroll-margin-top: 15rem;
    scroll-margin-bottom: 15rem;

    &.underlined {
      text-decoration: underline dotted;
    }

    &:hover,
    &.last-visited,
    &.active {
      &.underlined {
        text-decoration: none;
      }
    }

    &:hover {
      background: var(--flicker-color);
      color: var(--black);
      animation: flicker 0.4s steps(1, end) 1;
    }

    &.last-visited {
      background-color: var(--black);
      color: var(--bright-white);
      opacity: 0.5;
      background-size: 4px 4px;
      background-image: repeating-linear-gradient(
        45deg,
        var(--bright-black) 0,
        var(--bright-black) 1px,
        var(--black),
        var(--black) 50%
      );
    }

    &.active {
      background: var(--flicker-color);
      color: var(--black);
      animation: flicker 0.4s steps(1, end) 1;
    }

    &.shake-up,
    &.shake-down,
    &.shake-left,
    &.shake-right {
      padding: 1px 0.25rem;
      display: inline-block;
    }
    &.shake-up {
      animation: shake-up 0.1s;
    }
    &.shake-down {
      animation: shake-down 0.1s;
    }
    &.shake-left {
      animation: shake-left 0.1s;
    }
    &.shake-right {
      animation: shake-right 0.1s;
    }
  }

  @media (max-width: 500px) {
    a.navigable {
      padding: 0.25rem;

      &:hover,
      &.last-visited,
      &.active {
        &.underlined {
          text-decoration: underline dotted;
        }
      }

      &.last-visited,
      &.active {
        opacity: 1;
        background: transparent;
        animation: none;
        color: var(--active-color, inherit);
      }
    }
  }
</style>
