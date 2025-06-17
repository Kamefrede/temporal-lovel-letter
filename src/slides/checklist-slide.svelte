<script lang="ts">
  let {
    title,
    items,
  }: {
    title: string;
    items: string[];
  } = $props();
</script>

<section>
  <div class="p-8 flex flex-col items-start">
    <h1 class="text-5xl font-bold mb-12">{title}</h1>
    <ul class="space-y-3 text-left">
      {#each items as item (item)}
        <li class="text-2xl flex items-start gap-3">
          <span class="text-temporalp-500 mt-1">&#9744;</span>
          <span class="text-neutral-100">{item}</span>
        </li>
      {/each}
    </ul>
  </div>
</section>

<style>
  li::marker {
    content: "";
  }
</style>
