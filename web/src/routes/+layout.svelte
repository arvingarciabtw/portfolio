<script lang="ts">
  import { onMount } from "svelte";
  import "../global.css";
  import faviconForLight from "#lib/assets/favicon-for-light.png";
  import faviconForDark from "#lib/assets/favicon-for-dark.png";
  import { font } from "#lib/helpers/fonts.js";
  import { execute, move, navigate } from "#lib/helpers/navigation.js";
  import { scroll } from "#lib/helpers/scroll.js";
  import { settings } from "#lib/helpers/settings.js";
  import { theme } from "#lib/helpers/theme.js";
  import { global as G } from "#lib/stores/global.svelte.js";
  import Header from "#lib/components/header.svelte";
  import Footer from "#lib/components/footer.svelte";
  import Earth from "#lib/components/earth.svelte";

  let { children } = $props();

  let currentTheme = $state({
    val:
      typeof document !== "undefined"
        ? document.documentElement.getAttribute("data-theme") || ""
        : "",
  });
  let fontState = $state({
    size: 15,
    weight: 400,
  });

  function settingsListener(e: KeyboardEvent) {
    switch (e.key) {
      case "w":
        scroll.up();
        break;
      case "a":
        scroll.left();
        break;
      case "s":
        scroll.down();
        break;
      case "d":
        scroll.right();
        break;
      case "r":
        settings.reset(fontState);
        scroll.reset();
        G.activeRow = 1;
        G.activeIndex = 0;
        break;
      case "p":
        scroll.reset();
        G.activeRow = 1;
        G.activeIndex = 0;
        break;
      case "t":
        theme.mode(currentTheme);
        break;
      case "c":
        theme.contrast(currentTheme);
        break;
      case "+":
        font.size.increase(fontState);
        break;
      case "-":
        font.size.decrease(e, fontState);
        break;
      case "]":
        font.weight.increase(fontState);
        break;
      case "[":
        font.weight.decrease(fontState);
        break;
    }
  }

  function navigationListener(e: KeyboardEvent) {
    switch (e.key) {
      case "1":
        navigate("/");
        break;
      case "2":
        navigate("/projects");
        break;
      case "3":
        navigate("/oss");
        break;
      case "4":
        navigate("/about");
        break;
      case "h":
      case "ArrowLeft":
        move.left(e);
        break;
      case "j":
      case "ArrowDown":
        move.down(e);
        break;
      case "k":
      case "ArrowUp":
        move.up(e);
        break;
      case "l":
      case "ArrowRight":
        move.right(e);
        break;
      case " ":
      case "Enter":
        execute(e);
        break;
      case "b":
        history.back();
        break;
    }
  }

  onMount(() => {
    window.addEventListener("keydown", settingsListener);
    window.addEventListener("keydown", navigationListener);

    return () => {
      window.removeEventListener("keydown", settingsListener);
      window.removeEventListener("keydown", navigationListener);
    };
  });
</script>

<svelte:head>
  <link
    rel="icon"
    type="image/png"
    sizes="16x16"
    href={faviconForLight}
    media="(prefers-color-scheme: light)"
  />
  <link
    rel="icon"
    type="image/png"
    sizes="16x16"
    href={faviconForDark}
    media="(prefers-color-scheme: dark)"
  />
  <title>arvin</title>
</svelte:head>

<Header font={{ size: fontState.size, weight: fontState.weight }} />
<main>
  <div class="page-shell">
    <div class="page-content">
      {@render children()}
    </div>
    <aside class="art" aria-hidden="true">
      <div class="art-inner">
        <Earth />
      </div>
    </aside>
  </div>
</main>
<Footer />

<style>
  main {
    --page-padding: 1.25rem;
    --page-gap: 3rem;
    padding: 6rem 1rem 7rem;
    display: grid;
    justify-items: center;
    gap: 4rem;
  }
  .page-shell {
    padding: 0 var(--page-padding);
    width: 100%;
    max-width: var(--content-width);
    display: grid;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
    align-items: start;
    gap: var(--page-gap);
  }
  .page-content {
    grid-column: 1;
    min-width: 0;
  }
  .art {
    position: fixed;
    inset: 0;
    z-index: 0;
    display: grid;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
    grid-template-rows: 1fr;
    column-gap: var(--page-gap);
    align-items: center;
    padding-left: max(
      var(--page-padding),
      calc((100vw - var(--content-width)) / 2 + var(--page-padding))
    );
    padding-right: max(
      var(--page-padding),
      calc((100vw - var(--content-width)) / 2 + var(--page-padding))
    );
    pointer-events: none;
  }
  .art-inner {
    grid-column: 2;
    justify-self: start;
    display: flex;
    justify-content: center;
    container-type: inline-size;
    /* let the art use the page's outer margin on wide screens, up to a cap */
    width: min(
      calc(100% + max(0px, (100vw - var(--content-width)) / 2)),
      48rem
    );
  }

  @media (max-width: 1500px) {
    .page-shell {
      grid-template-columns: minmax(0, 1fr);
    }
    .art {
      display: none;
    }
  }

  @media (max-width: 700px) {
    main {
      --page-gap: 1.5rem;
    }
  }

  @media (max-width: 500px) {
    main {
      --page-padding: 0.25rem;
      padding: 5rem 1rem 2rem;
    }
  }
</style>
