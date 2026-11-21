<script lang="ts">
  import { global as G, pageMaps } from "#lib/stores/global.svelte.js";
  import { socials } from "#lib/data/data.js";
  import { groups } from "#lib/data/posts.js";
  import Navigable from "#lib/components/navigable.svelte";

  const rowMap: Record<number, number> = {
    0: 3,
    1: 2,
    2: 0,
  };

  function postRow(groupIndex: number, postIndex: number): number {
    const offset = groups
      .slice(0, groupIndex)
      .reduce((total, group) => total + group.posts.length, 0);

    return 3 + offset + postIndex;
  }

  groups.forEach((group, gIdx) => {
    group.posts.forEach((_, pIdx) => {
      rowMap[postRow(gIdx, pIdx)] = 0;
    });
  });

  G.maxRow = Object.keys(rowMap).length - 1;
  G.indexMap = pageMaps.home;

  $effect(() => {
    G.maxRowIndex = rowMap[G.activeRow] ?? 0;
  });
</script>

<div class="home-wrapper">
  <section class="author">
    <h1>arvin garcia</h1>
    <p class="description">backend intern @ cortico | cs @ mapúa</p>
    <ul class="social-list">
      <li class="social">
        <Navigable
          content={"cv"}
          href={"/cv.pdf"}
          external={false}
          row={1}
          idx={0}
          underlined={true}
          multi={true}
        />
      </li>
      <li class="separator">·</li>
      {#each socials as social, i (social)}
        <li class="social">
          <Navigable
            content={social.content}
            href={social.href}
            external={true}
            row={1}
            idx={i + 1}
            underlined={true}
            multi={true}
          />
        </li>
        {#if i != socials.length - 1}
          <li class="separator">·</li>
        {/if}
      {/each}
    </ul>
  </section>

  <section class="blog">
    <h1>
      blog
      <span class="separator">·</span>
      <span class="rss">
        <Navigable
          content={"rss"}
          href={"https://arvingarcia.com/rss.xml"}
          external={true}
          row={2}
          idx={0}
          underlined={true}
          multi={false}
        />
      </span>
    </h1>
    <p class="description">write, write, write!</p>
    {#each groups as group, gIdx (group)}
      <div class="year">
        <h2>{group.year}</h2>
        <ul class="article-list">
          {#each group.posts as post, pIdx (post)}
            <li class="article">
              <span class="pointer">*</span>
              <span class="content">
                <Navigable
                  content={post.title}
                  href={`/blog/${post.slug}`}
                  external={false}
                  row={postRow(gIdx, pIdx)}
                  idx={0}
                  underlined={false}
                  multi={false}
                />
                <span class="line"></span>
                <span class="date">{post.pubDate.slice(0, 6)}</span>
              </span>
            </li>
          {/each}
        </ul>
      </div>
    {/each}
  </section>
</div>

<style>
  .home-wrapper {
    padding: 0 1.25rem;
    width: 100%;
    max-width: 78rem;
    display: flex;
    flex-direction: column;
    gap: 3rem;
    --flicker-color: var(--home);
  }
  .author h1 {
    margin-bottom: 0.25rem;
  }
  section {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;

    .description {
      color: var(--white);
    }
  }
  .social-list {
    margin-left: -0.25rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    color: var(--white);
  }
  .blog {
    display: flex;
    flex-direction: column;
    gap: 2rem;
    text-transform: lowercase;
  }
  .blog .description {
    margin-top: -1.25rem;
  }
  .separator,
  .rss {
    color: var(--white);
  }
  .article-list {
    margin-top: 1.5rem;
  }
  .article {
    margin-bottom: 0.75rem;
    display: grid;
    grid-template-columns: max-content 1fr;
    align-items: center;
    gap: 0.5rem;

    .content {
      display: grid;
      grid-template-columns: max-content 1fr max-content;
      align-items: center;
      gap: 1.5rem;
      color: var(--white);
    }
  }
  .pointer {
    color: var(--white);
  }
  .line {
    margin-top: 0.625rem;
    border-bottom: 1px dotted var(--white);
  }
  .date {
    justify-self: end;
  }

  @media (max-width: 600px) {
    .article {
      margin-bottom: 0.5rem;
      align-items: start;
      gap: 0.375rem;

      .content {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: 0.25rem 1rem;
      }
    }
    .pointer {
      padding-top: 0.125rem;
      min-height: 100%;
    }
    .line {
      display: none;
    }
    .date {
      padding: 0 0.125rem;
    }
  }

  @media (max-width: 500px) {
    .pointer {
      padding-top: 0.25rem;
    }
    .home-wrapper {
      padding: 0 0.25rem;
    }
    .article-list {
      margin-top: 1rem;
    }
  }
</style>
