<script lang="ts">
  type Language = "ts" | "py" | "go";

  let {
    title,
    leftContent,
    rightContent,
    language,
    leftLabel,
    rightLabel,
  }: {
    title: string;
    leftContent: string;
    rightContent: string;
    language?: Language;
    leftLabel?: string;
    rightLabel?: string;
  } = $props();
</script>

<section>
  <div class="p-8 flex flex-col items-center">
    <h1 class="text-5xl font-bold mb-8">{title}</h1>
    <div class="flex gap-4 w-full">
      <div class="flex-1 flex flex-col min-w-0">
        {#if leftLabel}
          <h3 class="text-2xl font-semibold mb-4 text-temporalp-500">{leftLabel}</h3>
        {/if}
        {#if language}
          <pre class="side-by-side-code"><code data-trim data-noescape class={`hljs language-${language}`}>{leftContent}</code></pre>
        {:else}
          <p class="text-xl text-left">{leftContent}</p>
        {/if}
      </div>
      <div class="flex-1 flex flex-col min-w-0">
        {#if rightLabel}
          <h3 class="text-2xl font-semibold mb-4 text-accent-400">{rightLabel}</h3>
        {/if}
        {#if language}
          <pre class="side-by-side-code"><code data-trim data-noescape class={`hljs language-${language}`}>{rightContent}</code></pre>
        {:else}
          <p class="text-xl text-left">{rightContent}</p>
        {/if}
      </div>
    </div>
  </div>
</section>

<style>
  .side-by-side-code {
    font-size: 0.32em !important;
    overflow: hidden !important;
    max-width: 100%;
  }

  .side-by-side-code code {
    white-space: pre-wrap;
    word-break: break-word;
  }
</style>
