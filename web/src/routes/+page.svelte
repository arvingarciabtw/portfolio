<script lang="ts">
  import { global as G, pageMaps } from "#lib/stores/global.svelte.js";
  import { socials } from "#lib/data/data.js";
  import { groups } from "#lib/data/posts.js";
  import Navigable from "#lib/components/navigable.svelte";

  const rowMap: Record<number, number> = {
    0: 3,
    1: 2,
  };
  const rowMapLength = Object.keys(rowMap).length; // only works for some reason when stored in a variable

  function postRow(groupIndex: number, postIndex: number): number {
    const offset = groups
      .slice(0, groupIndex)
      .reduce((total, group) => total + group.posts.length, 0);

    return rowMapLength + offset + postIndex;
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
      <h1>
        <span class="visually-hidden">arvin garcia</span>
        <span class="ascii" aria-hidden="true">&nbsp;█████╗ ██████╗ ██╗   ██╗██╗███╗   ██╗     ██████╗  █████╗ ██████╗  ██████╗██╗ █████╗ 
██╔══██╗██╔══██╗██║   ██║██║████╗  ██║    ██╔════╝ ██╔══██╗██╔══██╗██╔════╝██║██╔══██╗
███████║██████╔╝██║   ██║██║██╔██╗ ██║    ██║  ███╗███████║██████╔╝██║     ██║███████║
██╔══██║██╔══██╗╚██╗ ██╔╝██║██║╚██╗██║    ██║   ██║██╔══██║██╔══██╗██║     ██║██╔══██║
██║  ██║██║  ██║ ╚████╔╝ ██║██║ ╚████║    ╚██████╔╝██║  ██║██║  ██║╚██████╗██║██║  ██║
╚═╝  ╚═╝╚═╝  ╚═╝  ╚═══╝  ╚═╝╚═╝  ╚═══╝     ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝ ╚═════╝╚═╝╚═╝  ╚═╝</span>
      </h1>
      <ul class="social-list">
        {#each socials as social, i (social)}
          <li class="social">
            <Navigable
              content={social.content}
              href={social.href}
              external={true}
              row={1}
              idx={i}
              underlined={true}
              multi={true}
            />
          </li>
          {#if i != socials.length - 1}
            <li class="separator">·</li>
          {/if}
        {/each}
        <li class="separator">·</li>
        <li class="social">
          <Navigable
            content={"rss"}
            href={"https://arvingarcia.com/rss.xml"}
            external={true}
            row={1}
            idx={2}
            underlined={true}
            multi={true}
          />
        </li>
      </ul>
      <p class="description">
        dev based in the philippines, currently @ cortico.
      </p>
      <p class="description">enjoyer of terminals, tuis, and design.</p>
      <p class="description ssh">ssh tui.arvingarcia.com</p>
    </section>

    <section class="blog">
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
    width: 100%;
    max-width: var(--content-width);
    display: flex;
    flex-direction: column;
    gap: 3rem;
    --flicker-color: var(--home);
  }
  .author {
    container-type: inline-size;
  }
  .author h1 {
    margin-bottom: 0.25rem;
  }
  .ascii {
    margin-bottom: 1.5rem;
    display: block;
    font-size: min(1rem, 1.25cqi);
    line-height: 1;
    white-space: pre;
    text-wrap: nowrap;
    overflow-wrap: normal;
    letter-spacing: -0.04em;
  }
  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
    border: 0;
  }
  section {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;

    .description {
      color: var(--white);
    }
    .description.ssh {
      margin-top: 1.5rem;
      color: var(--bright-blue);
    }
  }
  .social-list {
    margin-top: 0.25rem;
    margin-bottom: 1.5rem;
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
  .separator {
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
    .ascii {
      font-size: 0.625rem;
    }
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
    .ascii {
      margin-bottom: 0;
    }
    .pointer {
      padding-top: 0.25rem;
    }
    .social-list {
      margin-top: 1rem;
      margin-bottom: 0.75rem;
    }
    .article-list {
      margin-top: 1rem;
    }
    p.description.ssh {
      margin-top: 1rem;
    }
  }

  @media (max-width: 420px) {
    .ascii {
      font-size: 0.5rem;
    }
  }

  @media (max-width: 350px) {
    .ascii {
      font-size: 0.375rem;
    }
  }
</style>
