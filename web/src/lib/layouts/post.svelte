<script lang="ts">
  import type { Snippet } from "svelte";
  import { global as G } from "#lib/stores/global.svelte.js";
  import Navigable from "#lib/components/navigable.svelte";

  type Heading = {
    id: string;
    text: string;
  };

  type Props = {
    title: string;
    description: string;
    pubDate: string;
    plugin_data?: {
      toc?: {
        headings?: Heading[];
      };
    };
    children: Snippet;
  };

  let {
    title,
    description,
    pubDate,
    plugin_data,
    children,
  }: Props = $props();

  const toc = $derived([
    { text: title, href: "#title" },
    ...(plugin_data?.toc?.headings ?? []).map((heading) => ({
      text: heading.text,
      href: `#${heading.id}`,
    })),
  ]);

  G.activeRow = 1;
  G.activeIndex = 0;
  G.indexMap = {
    0: 0,
  };

  $effect(() => {
    G.maxRow = toc.length;
    G.maxRowIndex = G.activeRow === 0 ? 3 : 0;
  });

  function handleTocClick(e: MouseEvent, index: number) {
    if (index !== 0) return;

    e.preventDefault();
    window.scrollTo({ top: 0, behavior: "smooth" });
  }
</script>

<svelte:head>
  <meta name="description" content={description} />
</svelte:head>

<div class="post-wrapper">
  <aside>
    <div class="wrapper">
      <h1>table of contents</h1>
      <ul data-toc>
        {#each toc as item, i (item.href)}
          <li>
            <Navigable
              content={item.text}
              href={item.href}
              external={false}
              row={i + 1}
              idx={0}
              underlined={false}
              multi={false}
              onclick={(e: MouseEvent) => handleTocClick(e, i)}
            />
          </li>
        {/each}
      </ul>
    </div>
  </aside>
  <article class="post">
    <div class="title" id="title">
      <a href="#title">
        {title}
      </a>
    </div>
    <time>{pubDate}</time>
    {@render children()}
  </article>
</div>

<style>
  .post-wrapper {
    width: 100%;
    max-width: var(--content-width);
    display: grid;
    grid-template-columns: 200px minmax(0, 1fr);
    gap: 3rem;
    --flicker-color: var(--blog);
    --active-color: var(--flicker-color);
  }
  .post {
    display: grid;
    text-transform: lowercase;

    .title {
      scroll-margin-top: 6rem;
    }

    time {
      display: block;
      margin: 0.75rem 0 3rem;
    }

    :global(p) {
      margin-bottom: 2rem;
      line-height: 2;
      color: var(--white);
    }
    :global(li) {
      line-height: 2;
    }
    :global(h1) {
      scroll-margin-top: 6rem;
      scroll-margin-bottom: 0rem;
    }
    :global(h2) {
      margin-top: 1rem;
      margin-bottom: 0.75rem;
      scroll-margin-top: 6rem;
      scroll-margin-bottom: 6rem;

      &::before {
        content: "## ";
      }
    }
    :global(a) {
      color: var(--flicker-color);
    }
    :global(a:not(div.title > a):not(ul > li > a)) {
      text-decoration: underline dotted;
      &:hover {
        text-decoration: none;
      }
    }
    :global(ul > li > a) {
      &:hover {
        text-decoration: underline dotted;
      }
    }
    :global(ul) {
      margin: 1rem 0 3rem;
      display: flex;
      flex-direction: column;
      gap: 0.125rem;
      color: var(--white);

      :global(li) {
        &::before {
          content: "* ";
        }
      }
    }
    :global(h2 + ul) {
      color: var(--flicker-color);
    }
    :global(ol) {
      margin-bottom: 3rem;
      padding-left: 1.625rem;
      display: flex;
      flex-direction: column;
      gap: 0.125rem;
      list-style-type: decimal;
      color: var(--white);
    }
    :global(pre) {
      margin-bottom: 3rem;
      padding: 1.5rem;
      background: var(--black-alt);
      overflow-x: auto;
      scrollbar-width: none;
      -ms-overflow-style: none;
    }
    :global(pre),
    :global(code) {
      text-transform: none;
    }
    :global(code) {
      padding: 0.25rem 0.5rem;
      background: var(--black-alt);
      border: 1px dashed var(--black-alt-2);
      color: var(--bright-white);
    }
    :global(pre code) {
      padding: 0;
      background: transparent;
      border: none;
    }
    :global(blockquote) {
      margin-bottom: 2rem;
      padding-left: 1.5rem;
      border-left: 4px solid var(--bright-black);
      opacity: 0.4;
    }
    :global(blockquote > p) {
      margin-bottom: 0;
      color: var(--bright-white);
    }
  }
  aside {
    margin-left: -0.25rem;
    position: relative;
    border-right: 1px dotted var(--bright-black);
  }
  aside .wrapper {
    position: sticky;
    top: 6rem;
    left: 0;
    max-height: calc(100dvh - 7rem);
    display: flex;
    flex-direction: column;
  }
  aside ul {
    margin-top: 2rem;
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
    text-transform: lowercase;
    min-height: 0;
    overflow-y: auto;
    scrollbar-width: none;
    -ms-overflow-style: none;

    &::-webkit-scrollbar {
      display: none;
    }
  }
  aside h1 {
    padding: 0 0.25rem;
    color: var(--flicker-color);
  }
  aside ul li {
    line-height: 2;
    color: var(--bright-white);
  }

  @media (max-width: 750px) {
    .post-wrapper {
      grid-template-columns: minmax(0, 1fr);
    }
    aside {
      display: none;
    }
  }

  @media (max-width: 500px) {
    .post {
      :global(ul) {
        gap: 0rem;
      }
      :global(blockquote) {
        padding-left: 1rem;
      }
    }
  }
</style>
